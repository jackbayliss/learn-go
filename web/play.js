"use strict";
// The hands-on pieces of a lesson. Each takes the text of its block and gives
// back something to put on the page.
const play = ({ el, paint, block, example, execute, state, save, win, miss, shuffle }) => {
  const tidy = (text) => text.trim().replace(/[ \t]+$/gm, "");
  // The first lines are the same in every program, so leave them out when
  // you're only reading.
  const body = (code) => code.replace(/^package main\n\n(?:import (?:"[^"]+"|\([^)]*\))\n\n)?/, "");
  const inline = (text) => marked.parseInline(text);

  const pairs = (lines) => lines.split("\n").filter(Boolean).map((line) => line.split(" => "));

  // tap is a line of code in pieces. Tap one to see what it means, then answer
  // questions by tapping the right one.
  function tap(text, key, lesson) {
    const [code, notes, asks = ""] = text.split("\n---\n");
    const questions = pairs(asks), found = new Set();
    const line = el("pre", { className: "pieces" }), words = el("p", { className: "meaning", ariaLive: "polite" }), count = el("p", { className: "count" });
    let at = 0, asked = -1;

    const ask = (before = "") => {
      const question = questions[++asked];
      words.innerHTML = before + (question ? `<b>${inline(question[0])}</b>` : questions.length ? "<b>That's all of them. You can read this line.</b>" : "<b>That's the whole line.</b>");
      if (!question) win(`${lesson.slug}/tap${key}`, 5);
      count.textContent = question ? `Tap the answer. Question ${asked + 1} of ${questions.length}.` : "";
    };
    const pieces = pairs(notes).map(([piece, meaning]) => {
      const start = code.indexOf(piece, at);
      line.append(code.slice(at, start));
      at = start + piece.length;
      const button = el("button", { innerHTML: paint(piece, "go"), onclick: () => {
        for (const other of pieces) other.classList.remove("on", "yes", "no");
        button.classList.add("on", "seen");
        if (asked >= 0 && questions[asked]) {
          const right = questions[asked][1] === piece;
          button.classList.add(right ? "yes" : "no");
          if (right) ask("Yes! ");
          else words.innerHTML = `Not that one. You tapped: ${inline(meaning)}<br><b>${inline(questions[asked][0])}</b>`;
          return;
        }
        words.innerHTML = inline(meaning);
        found.add(button);
        count.textContent = found.size < pieces.length ? `${found.size} of ${pieces.length}` : "";
        if (found.size === pieces.length && asked < 0) count.replaceChildren(el("button", { className: "go", textContent: questions.length ? "Now test me" : "Got it", onclick: () => ask() }));
      } });
      line.append(button);
      return button;
    });
    line.append(code.slice(at));
    words.textContent = "Tap each piece to see what it means.";
    return el("div", { className: "play-box" }, line, words, count);
  }

  // recall turns a tap's questions into quizzes, to ask again later.
  function recall(text) {
    const [code, notes, asks = ""] = text.split("\n---\n"), pieces = pairs(notes);
    return pairs(asks).map(([question, answer]) => {
      const others = shuffle([...new Set(pieces.map(([piece]) => piece))].filter((piece) => piece !== answer)).slice(0, 2);
      const choice = (piece) => `- [${piece === answer ? "x" : " "}] \`${piece}\``;
      return [question, "", "```go", code, "```", "", ...[answer, ...others].map(choice), `> ${pieces.find(([piece]) => piece === answer)[1]}`].join("\n");
    });
  }

  // guess asks what a program prints before letting you run it. The rest of
  // the step waits for your answer.
  function guess(code, want, key, lesson, answered) {
    const guesses = (state(lesson).guesses ??= {}), box = el("div", { className: "play-box" });
    const show = () => {
      const right = tidy(guesses[key]) === tidy(want), said = guesses[key].trim();
      box.replaceChildren(el("b", { textContent: right ? "✓ Spot on" : said ? "Not what you'd expect!" : "Here's what it prints" }));
      if (!right && said) box.append(el("p", { textContent: "You said:" }), el("pre", { textContent: said }), el("p", { textContent: "It prints:" }));
      box.append(el("pre", { textContent: want }), example(code));
    };
    if (guesses[key] !== undefined) {
      show();
      return { box, waiting: false };
    }

    const lines = want.split("\n").length, input = el("textarea", { rows: Math.max(lines, 2), spellcheck: false, autocapitalize: "off", ariaLabel: "What will it print?", placeholder: "Type what you think it prints" });
    const answer = (text) => {
      guesses[key] = text;
      if (tidy(text) === tidy(want)) win(`${lesson.slug}/guess${key}`, 10);
      else if (text) miss();
      save();
      show();
      answered();
    };
    const check = el("button", { className: "go", textContent: "Check my guess", onclick: () => (input.value.trim() ? answer(input.value) : input.focus()) });
    box.append(
      el("b", { textContent: "What will this print?" }), block(body(code), "go"), input,
      el("div", { className: "row" }, check, el("button", { textContent: "No idea, show me", onclick: () => answer("") })),
    );
    return { box, waiting: true };
  }

  // order gives you the lines of main in a jumble. Any order that prints the
  // right thing is right, because it really runs.
  function order(code, want, key, lesson) {
    const start = code.indexOf("func main() {\n") + "func main() {\n".length, end = code.lastIndexOf("\n}");
    const lines = code.slice(start, end).split("\n").map((line) => line.trim()).filter(Boolean);
    const done = (state(lesson).orders ??= {});
    const spare = el("div", { className: "lines" }), yours = el("div", { className: "lines yours" }), out = el("pre", { className: "out", hidden: true });
    const title = el("b"), verdict = el("p", { className: "verdict" }), label = () => { title.textContent = done[key] ? "✓ In order" : "Put it in order"; };
    // The same jumble each time, but never already in order.
    const jumble = lines.map((line, i) => ({ line, at: (i * 7 + 3) % lines.length, i })).sort((a, b) => a.at - b.at || b.i - a.i);
    if (jumble.every(({ i }, n) => i === n)) jumble.reverse();
    let chosen = [];

    const draw = () => {
      let depth = 0;
      const line = (piece, indent, move) => el("button", { innerHTML: paint(piece.line, "go"), style: `margin-left:${indent * 26}px`, onclick: move });
      yours.replaceChildren(...chosen.map((piece) => {
        if (/^[})]/.test(piece.line)) depth = Math.max(depth - 1, 0);
        const button = line(piece, depth, () => { chosen = chosen.filter((other) => other !== piece); draw(); });
        if (/[{(]$/.test(piece.line)) depth++;
        return button;
      }));
      if (!chosen.length) yours.append(el("p", { textContent: "Tap the lines below in the order they should run. Tap one again to take it out." }));
      spare.replaceChildren(...jumble.filter((piece) => !chosen.includes(piece)).map((piece) => line(piece, 0, () => { chosen.push(piece); draw(); })));
      run.disabled = chosen.length < lines.length;
    };
    const run = el("button", { className: "go", textContent: "Run", onclick: async () => {
      const result = await execute(code.slice(0, start) + chosen.map(({ line }) => `\t${line}`).join("\n") + code.slice(end), run, out);
      if (!result) return;
      const right = !result.error && tidy(result.output) === tidy(want);
      verdict.textContent = right ? "Got it!" : "Not yet. Move some lines and try again.";
      verdict.classList.toggle("right", right);
      if (right) {
        done[key] = true;
        win(`${lesson.slug}/order${key}`, 10);
        save();
        label();
      } else miss("broken");
    } });
    label();
    draw();

    const above = body(code.slice(0, start)).replace(/func main\(\) \{\n$/, "").trim();
    const box = el("div", { className: "play-box" }, title);
    if (above) box.append(block(above, "go"));
    box.append(el("p", { textContent: "It should print:" }), el("pre", { textContent: want }), yours, spare, el("div", { className: "row" }, run, el("button", { textContent: "Clear", onclick: () => { chosen = []; draw(); } })), out, verdict);
    return box;
  }

  // trace walks through a program one line at a time, showing what each
  // variable holds. A value such as "→ main user" is a pointer to a variable.
  function trace(code, text) {
    const shown = body(code).split("\n"), steps = text.split("\n\n").map((step) => {
      const [first, ...rest] = step.split("\n"), [where, words] = first.split(" => ");
      const values = rest.filter((line) => !line.startsWith("prints ")).map((line) => {
        const [name, value] = line.split(/ = (.*)/), [frame, ...variable] = name.split(" ");
        return { name, frame, variable: variable.join(" "), value };
      });
      return { at: shown.findIndex((line) => line.includes(where)), words, values, prints: rest.filter((line) => line.startsWith("prints ")).map((line) => line.slice(7)) };
    });
    const rows = paint(shown.join("\n"), "go").split("\n").map((html) => el("div", { innerHTML: html || " " }));
    const memory = el("div", { className: "memory" }), words = el("p", { className: "meaning", ariaLive: "polite" }), count = el("span"), prints = el("pre", { className: "prints" });
    let at = 0;

    const go = (to) => {
      const before = to ? steps[to - 1].values : [], { at: row, values, words: said, prints: output } = steps[(at = to)];
      rows.forEach((node, i) => node.classList.toggle("on", i === row));
      words.innerHTML = inline(said);
      const targets = values.map(({ value }) => value.match(/^→ (.+)$/)?.[1]).filter(Boolean);
      const frames = [...new Set(values.map(({ frame }) => frame))].map((frame) => el("div", { className: "frame" }, el("b", { textContent: frame }), ...values.filter((value) => value.frame === frame).map(({ name, variable, value }) => {
        const old = before.find((other) => other.name === name);
        const target = value.match(/^→ (.+)$/)?.[1];
        return el("div", { className: `slot${old?.value !== value ? " fresh" : ""}${target ? " pointer" : ""}${targets.includes(name) ? " target" : ""}` }, el("span", { textContent: variable }), el("code", { textContent: target ? `→ ${target.split(" ").slice(1).join(" ")}` : value }));
      })));
      memory.replaceChildren(...frames);
      prints.textContent = output.length ? output.join("\n") : "Nothing printed yet";
      count.textContent = `Step ${to + 1} of ${steps.length}`;
      back.disabled = to === 0;
      next.disabled = to === steps.length - 1;
    };
    const back = el("button", { textContent: "Back", onclick: () => go(at - 1) }), next = el("button", { className: "go", textContent: "Next line", onclick: () => go(at + 1) });
    go(0);
    return el("div", { className: "play-box trace" }, el("b", { textContent: "Step through it" }), el("div", { className: "stage" }, el("pre", { className: "rows" }, ...rows), el("div", {}, memory, prints)), words, el("div", { className: "row" }, back, next, count));
  }

  return { tap, recall, guess, order, trace };
};
