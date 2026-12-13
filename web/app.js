"use strict";
(async () => {
  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector) => document.querySelectorAll(selector);
  const escape = (text) => text.replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);
  function el(tag, props = {}, ...children) {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children);
    return node;
  }

  /* Saved progress */

  const KEY = "learn-go";
  const blank = () => ({ version: 1, current: "", lessons: {}, words: [], fixed: [], points: {}, run: 0, day: "", days: 0 });
  let saved = blank();
  try { saved = { ...blank(), ...JSON.parse(localStorage.getItem(KEY) ?? "{}") }; } catch {}

  function save() {
    try {
      localStorage.setItem(KEY, JSON.stringify(saved));
      $("#saved").textContent = "Saved";
    } catch {
      $("#saved").textContent = "Your browser won't save here";
    }
  }

  const course = await (await fetch("course.json")).json();
  const lessons = course.parts.flatMap((part) => part.lessons);
  const scratchpad = {
    slug: "scratchpad", title: "Scratchpad", scratch: true,
    text: "Try anything you like here. Press **Run** to see what it prints.\n\nIt's saved like everything else.",
    starter: 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("Hello!")\n}\n',
  };
  const state = (lesson) => (saved.lessons[lesson.slug] ??= { step: 0, code: lesson.starter, quiz: {}, hints: 0, done: false });
  let current;
  const { win, miss, sheet } = fun({ el, saved: () => saved, save });

  /* Showing code */

  const PHP = /(\/\/[^\n]*)|(&#39;.*?&#39;|&#34;.*?&#34;)|(\$\w+)|\b(abstract|array|bool|catch|class|clone|const|echo|else|elseif|extends|false|final|finally|fn|for|foreach|function|if|implements|instanceof|int|interface|match|namespace|new|null|private|protected|public|readonly|return|static|string|switch|throw|true|try|use|while|as|float|void|mixed|default|self)\b/g;

  function paint(code, language) {
    if (language === "php") {
      return escape(code).replace(PHP, (all, comment, string, variable) => `<span class="cm-${comment ? "comment" : string ? "string" : variable ? "variable-2" : "keyword"}">${all}</span>`);
    }
    if (language !== "go") return escape(code);

    const mode = CodeMirror.getMode({ indentUnit: 4 }, "text/x-go"), status = CodeMirror.startState(mode);
    return code.split("\n").map((line) => {
      const stream = new CodeMirror.StringStream(line, 4);
      let html = "";
      while (!stream.eol()) {
        const style = mode.token(stream, status), text = escape(stream.current());
        html += style ? `<span class="cm-${style}">${text}</span>` : text;
        stream.start = stream.pos;
      }
      return html;
    }).join("\n");
  }

  const block = (code, language) => el("pre", { className: "static", innerHTML: `<code>${paint(code, language)}</code>` });

  const options = (play) => ({
    mode: "text/x-go", indentUnit: 4, tabSize: 4, indentWithTabs: true, lineNumbers: true, autoCloseBrackets: true, matchBrackets: true,
    // Tab indents, so Esc is the way out for someone using only a keyboard.
    extraKeys: { "Ctrl-Enter": play, "Cmd-Enter": play, Esc: (cm) => cm.getInputField().blur() },
  });

  /* Running code */

  async function ready(box) {
    const bar = el("progress", { max: 1, value: 0 }), words = el("p", {}, "Getting Go ready…");
    const timer = setTimeout(() => box.replaceChildren(words, bar), 150);
    try {
      await golang.load(course.assets, (part, total) => {
        bar.value = part;
        words.textContent = part < 1 ? `Downloading Go: ${Math.round((part * total) / 1e6)} of ${Math.round(total / 1e6)} MB. This only happens once.` : "Starting Go…";
      });
    } finally {
      clearTimeout(timer);
    }
  }

  function explain(text, notes) {
    for (const [pattern, words] of notes) {
      const match = text.match(pattern);
      if (match) return words.replace(/\$(\d)/g, (_, n) => escape(match[n] ?? ""));
    }
  }

  function problems(error, jump) {
    const lines = error.trim().split("\n").filter((line) => !/^#|too many errors/.test(line));
    const shown = lines.slice(0, 4).map((line) => {
      const match = line.match(/^(?:\.?\/)?(\w+\.go):(\d+):(\d+): (.*)$/);
      const text = match ? match[4] : line, help = explain(text, ERRORS);
      const inTests = match?.[1] === "exercise_test.go";
      const box = el("div", { className: "problem" });
      if (match && jump && !inTests) box.append(el("button", { textContent: `Line ${match[2]}`, onclick: () => jump(match[2] - 1, match[3] - 1) }));
      else if (match) box.append(el("b", { textContent: inTests ? "The tests say: " : `Line ${match[2]}: ` }));
      box.append(el("code", { textContent: text }));
      if (help) box.append(el("p", { innerHTML: help }));
      return box;
    });
    if (lines.length > 4) shown.push(el("p", { textContent: `And ${lines.length - 4} more. Fix the first one first, because it often causes the rest.` }));
    return shown;
  }

  function outcome({ output, stopped }) {
    const help = stopped ?? explain(output, CRASHES);
    return help ? [el("p", { className: "problem", innerHTML: help })] : [];
  }

  const readable = (name) => {
    const words = name.replace(/^Test/, "").replace(/([a-z\d])([A-Z])/g, "$1 $2").split(" ");
    return words.map((word, i) => (i ? word.toLowerCase() : word)).join(" ");
  };

  // tests reads what `go test -v` prints into a list of tests.
  function tests(output) {
    const found = [];
    for (const line of output.split("\n")) {
      const started = line.match(/^=== RUN\s+(Test[^/\s]+)$/), ended = line.match(/^--- (PASS|FAIL): (\S+)/);
      if (started) found.push({ name: started[1], lines: [], passed: false });
      else if (ended) found.find(({ name }) => name === ended[2]).passed = ended[1] === "PASS";
      else if (found.length && line.trim() && !/^\s*(===|---)|^(PASS|FAIL)$/.test(line)) found.at(-1).lines.push(line.replace(/^\s*exercise_test\.go:\d+: /, "").replace(/^ {4,8}/, ""));
    }
    return found;
  }

  /* The editor */

  const editor = CodeMirror($("#editor"), options(() => run()));
  const documents = {};
  let pause;

  function tab(name) {
    for (const button of $$("#tabs button")) button.setAttribute("aria-pressed", button.dataset.tab === name);
    editor.swapDoc(documents[name]);
    editor.setOption("readOnly", name === "test");
  }

  function view(name) {
    $("main").dataset.view = name;
    for (const button of $$("#views button")) button.setAttribute("aria-pressed", button.dataset.view === name);
    editor.refresh();
  }

  function jump(line, column) {
    tab("code");
    view("code");
    editor.setCursor(line, column);
    editor.focus();
    const mark = editor.addLineClass(line, "background", "oops");
    const clear = () => { editor.removeLineClass(mark, "background", "oops"); editor.off("change", clear); };
    editor.on("change", clear);
  }

  editor.on("change", () => {
    if (!current || editor.getDoc() !== documents.code) return;
    state(current).code = editor.getValue();
    $("#saved").textContent = "";
    clearTimeout(pause);
    pause = setTimeout(save, 300);
  });

  function replace(code) {
    if (code === documents.code.getValue()) return;
    const cursor = documents.code.getCursor();
    documents.code.setValue(code);
    documents.code.setCursor(cursor);
  }

  async function busy(work) {
    const box = $("#result"), buttons = [$("#run"), $("#tidy")];
    if (buttons[0].disabled) return;
    for (const button of buttons) button.disabled = true;
    try {
      await ready(box);
      box.replaceChildren(el("p", { textContent: "Running…" }));
      await work(box, current);
    } catch (error) {
      box.replaceChildren(el("p", { className: "problem", textContent: error.message }));
    } finally {
      for (const button of buttons) button.disabled = false;
    }
  }

  const tidy = () => busy(async (box, lesson) => {
    const result = await golang.format(documents.code.getValue());
    if (lesson !== current) return box.replaceChildren();
    if (!result.error) replace(result.code);
    box.replaceChildren(...(result.error ? problems(result.error, jump) : []));
  });

  const run = () => busy(async (box, lesson) => {
    tab("code");
    const tidied = await golang.format(documents.code.getValue());
    if (lesson !== current) return box.replaceChildren();
    // Code the formatter can't read goes on to the compiler, whose errors are
    // the ones you'll meet everywhere else.
    const code = tidied.error ? documents.code.getValue() : tidied.code;
    replace(code);

    const result = await golang.run(code, lesson.test);
    if (lesson !== current) return box.replaceChildren();
    if (result.error) {
      miss("broken");
      return box.replaceChildren(...problems(result.error, jump));
    }
    if (lesson.scratch) return box.replaceChildren(el("pre", { textContent: result.output || "It ran, but printed nothing." }), ...outcome(result));

    const found = tests(result.output);
    const rows = found.map((test) => {
      const row = el("div", { className: test.passed ? "test" : "test fail" }, el("b", { textContent: test.passed ? "✓" : "✗" }), el("span", { textContent: readable(test.name) }));
      if (test.lines.length) row.append(el("pre", { textContent: test.lines.slice(0, 12).join("\n") }));
      return row;
    });
    box.replaceChildren(...rows, ...(result.code ? outcome(result) : []));
    if (result.code === 0 && found.length && found.every((test) => test.passed)) finish(lesson, code, box);
    else miss("broken");
    box.scrollTop = 0;
  });

  // learn ticks off the keywords you typed. Those the starter came with don't
  // count.
  function learn(lesson, code) {
    const count = (text) => {
      const all = {};
      for (const [word] of text.replace(/\/\/.*|"(?:\\.|[^"\\])*"|`[^`]*`/g, "").matchAll(/\w+/g)) all[word] = (all[word] ?? 0) + 1;
      return all;
    };
    const before = count(lesson.starter), after = count(code);
    const fresh = Object.keys(KEYWORDS).filter((word) => (after[word] ?? 0) > (before[word] ?? 0) && !saved.words.includes(word));
    saved.words.push(...fresh);
    return fresh;
  }

  function finish(lesson, code, box) {
    const fresh = learn(lesson, code), next = lessons[lessons.indexOf(lesson) + 1];
    const part = course.parts.find(({ lessons }) => lessons.includes(lesson));
    const unaided = !state(lesson).done && state(lesson).hints === 0;
    state(lesson).done = true;
    save();
    win(lesson.slug, (lesson.title.startsWith("Project") ? 60 : 30) + (unaided ? 10 : 0), "done");
    header();

    const won = el("div", { className: "won" }, el("p", { textContent: fresh.length ? `All passing! New keywords: ${fresh.join(", ")}.` : "All passing!" }));
    if (unaided) won.append(el("p", { textContent: "No hints either. 10 bonus points." }));
    if (!part.soon?.length && part.lessons.every(({ slug }) => saved.lessons[slug]?.done)) won.append(el("p", { textContent: `That's all of part ${part.title} ${part.win}` }));
    won.append(next ? el("button", { className: "go", textContent: `Next: ${next.title}`, onclick: () => open(next) }) : "That's every lesson written so far.");
    box.prepend(won);
  }

  /* The lesson */

  // execute runs a program and shows what happened in out.
  async function execute(code, button, out) {
    if (button.disabled) return;
    button.disabled = true;
    out.hidden = false;
    try {
      await ready(out);
      out.textContent = "Running…";
      const result = await golang.run(code);
      if (result.error) out.replaceChildren(...problems(result.error));
      else out.replaceChildren(result.output || "It ran, but printed nothing.", ...outcome(result));
      return result;
    } catch (error) {
      out.textContent = error.message;
    } finally {
      button.disabled = false;
    }
  }

  function example(code, { label = "Change it and run it again", changed, finished } = {}) {
    const holder = el("div"), out = el("pre", { className: "out", hidden: true }), button = el("button", { className: "go", textContent: "Run" });
    const start = async () => {
      const result = await execute(cm.getValue(), button, out);
      if (result) finished?.(result.output ?? "", cm.getValue());
    };
    const cm = CodeMirror(holder, { ...options(start), value: code, viewportMargin: Infinity });
    if (changed) cm.on("change", () => changed(cm.getValue()));
    button.onclick = start;
    setTimeout(() => cm.refresh());

    return el("div", { className: "example" }, holder, el("div", { className: "play" }, button, label), out);
  }

  // A challenge is an example with a target: make it print what's wanted.
  function challenge(code, want, answer, key, lesson) {
    const tries = (state(lesson).tries ??= {}), attempt = (tries[key] ??= { code, done: false });
    const tidy = (text) => text.trim().replace(/[ \t]+$/gm, "");
    const title = el("b"), verdict = el("p", { className: "verdict" });
    const label = () => { title.textContent = attempt.done ? "✓ Challenge done" : "Challenge"; };
    const reveal = el("button", { textContent: "Show me", onclick: () => reveal.replaceWith(block(answer, "go")) });

    const box = example(attempt.code, {
      label: "Make it print what's wanted",
      changed: (text) => { attempt.code = text; clearTimeout(pause); pause = setTimeout(save, 300); },
      finished: (output, text) => {
        const right = tidy(output) === tidy(want);
        verdict.textContent = right ? "Got it!" : "Not yet. Compare it with what it should print.";
        verdict.classList.toggle("right", right);
        if (!right || attempt.done) return;
        const fresh = learn({ starter: code }, text);
        if (fresh.length) verdict.textContent = `Got it! New keywords: ${fresh.join(", ")}.`;
        attempt.done = true;
        win(`${lesson.slug}/try${key}`, 10);
        save();
        header();
        label();
      },
    });
    label();

    return el("div", { className: "try" }, title, el("p", { textContent: "It should print:" }), el("pre", { textContent: want }), box, verdict, reveal);
  }

  // warmups picks two questions from earlier lessons, starting with any you
  // got wrong and haven't put right since.
  function warmups(lesson) {
    const earlier = lessons.slice(0, Math.max(lessons.indexOf(lesson), 0)).filter((other) => saved.lessons[other.slug]);
    const asked = earlier.flatMap((other) => marked.lexer(other.text).filter(({ lang }) => lang === "quiz").map(({ text }, i) => {
      const right = text.split("\n").filter((line) => /^- \[[ x]\] /.test(line)).findIndex((line) => line.startsWith("- [x]"));
      const id = `${other.slug}/${i}`, answer = state(other).quiz[i];
      return { id, text, wrong: answer !== undefined && answer !== right && !saved.fixed.includes(id), right, seen: answer !== undefined };
    })).filter(({ seen }) => seen);
    const shuffled = asked.map((question) => [Math.random() - (question.wrong ? 1 : 0), question]).sort(([a], [b]) => a - b).map(([, question]) => question);
    const ids = (state(lesson).warmup ??= shuffled.slice(0, 2).map(({ id }) => id));
    return ids.map((id) => asked.find((question) => question.id === id)).filter(Boolean);
  }

  function quiz(text, key, lesson, answered) {
    const lines = text.split("\n"), isChoice = (line) => /^- \[[ x]\] /.test(line);
    const choices = lines.filter(isChoice), right = choices.findIndex((line) => line.startsWith("- [x]"));
    const why = lines.filter((line) => line.startsWith("> ")).map((line) => line.slice(2)).join(" ");
    const { quiz: answers } = state(lesson);

    const show = () => {
      buttons.forEach((button, i) => {
        button.disabled = true;
        if (i === right) button.classList.add("yes");
        else if (i === answers[key]) button.classList.add("no");
      });
      box.append(el("div", { innerHTML: marked.parse(`**${answers[key] === right ? "Yes!" : "Not quite."}** ${why}`) }));
    };
    const buttons = choices.map((line, i) => el("button", { innerHTML: marked.parseInline(line.slice(6)), onclick: () => {
      answers[key] = i;
      if (i === right) win(`${lesson.slug}/quiz${key}`, 5);
      else miss();
      save();
      show();
      answered();
    } }));
    const box = el("div", { className: "quiz" }, el("div", { innerHTML: marked.parse(lines.slice(0, lines.findIndex(isChoice)).join("\n")) }), ...buttons);
    if (answers[key] !== undefined) show();

    return { box, waiting: () => answers[key] === undefined };
  }

  function hints(list, lesson) {
    const box = el("div"), more = el("button");
    const draw = () => {
      const { hints: shown } = state(lesson);
      more.textContent = shown >= list.length ? "Show me the answer" : shown ? "Another hint" : "I'm stuck, give me a hint";
      box.replaceChildren(...list.slice(0, shown).map((hint) => el("div", { className: "hint", innerHTML: marked.parse(hint) })));
      if (shown <= list.length) box.append(more);
      else box.append(block(lesson.solution.trim(), "go"), el("p", { textContent: "Read it, then type it yourself. Typing it is what makes it stick." }));
    };
    more.onclick = () => { state(lesson).hints++; save(); draw(); };
    draw();
    return box;
  }

  // A lesson's ## headings split it into steps, which show one at a time.
  function steps(lesson) {
    const all = [{ title: "", tokens: [] }];
    for (const token of marked.lexer(lesson.text)) {
      if (token.type === "heading" && token.depth === 2) all.push({ title: token.text, tokens: [] });
      else if (token.type !== "space") all.at(-1).tokens.push(token);
    }
    return all.filter((step) => step.title || step.tokens.length);
  }

  const { tap, guess, order, trace } = play({ el, paint, block, example, execute, state, save, win, miss });

  function render(lesson) {
    const article = $("#lesson"), all = steps(lesson), quizzes = [], progress = state(lesson);
    let questions = 0, challenges = 0, guesses = 0, orders = 0, taps = 0, held = false;

    const draw = ({ title, tokens }) => {
      const section = el("section"), clues = [];
      let i = 0;
      if (title) section.append(el("h3", { innerHTML: marked.parseInline(title) }));
      // fill adds the rest of the step, stopping at a guess you haven't made.
      const fill = () => {
        for (held = false; i < tokens.length && !held; i++) {
          const { type, lang, text } = tokens[i];
          if (type === "table") section.append(el("div", { className: "wrap", innerHTML: marked.parser([tokens[i]]) }));
          else if (type !== "code") section.insertAdjacentHTML("beforeend", marked.parser([tokens[i]]));
          else if (lang === "go run") section.append(example(text));
          else if (lang === "tap") section.append(tap(text, taps++, lesson));
          else if (lang === "go order") section.append(order(text, tokens[++i].text, orders++, lesson));
          else if (lang === "go trace") section.append(trace(text, tokens[++i].text));
          else if (lang === "go guess") {
            const { box, waiting } = guess(text, tokens[++i].text, guesses++, lesson, () => { fill(); place(); });
            section.append(box);
            held = waiting;
          } else if (lang === "go try") section.append(challenge(text, tokens[++i].text, tokens[++i].text, challenges++, lesson));
          else if (lang === "hint") clues.push(text);
          else if (lang === "quiz") {
            quizzes.push(quiz(text, questions++, lesson, check));
            section.append(quizzes.at(-1).box);
          } else if (lang === "php" && tokens[i + 1]?.lang === "go") {
            section.append(el("div", { className: "pair" }, el("div", {}, el("b", { textContent: "PHP" }), block(text, "php")), el("div", {}, el("b", { textContent: "Go" }), block(tokens[++i].text, "go"))));
          } else section.append(block(text, lang));
        }
        if (!held && clues.length) section.append(hints(clues, lesson));
      };
      fill();
      article.append(section);
      return section;
    };

    const next = el("button", { className: "go next" });
    const check = () => {
      next.disabled = quizzes.some((question) => question.waiting());
      next.textContent = next.disabled ? "Pick an answer to carry on" : "Continue";
    };
    const place = () => {
      next.remove();
      if (progress.step < all.length - 1 && !held) article.append(next);
      check();
    };
    next.onclick = () => {
      const section = draw(all[++progress.step]);
      save();
      place();
      section.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
    };

    progress.step = Math.min(progress.step, all.length - 1);
    article.replaceChildren(el("h2", { textContent: lesson.title }));
    const warm = lesson.scratch ? [] : warmups(lesson);
    if (warm.length) {
      const box = el("details", { className: "warmup", open: !progress.done && progress.step === 0 }, el("summary", { textContent: "Warm-up: do you still remember?" }));
      warm.forEach(({ id, text, right }, i) => {
        box.append(quiz(text, `warmup${i}`, lesson, () => { if (progress.quiz[`warmup${i}`] === right && !saved.fixed.includes(id)) { saved.fixed.push(id); save(); } }).box);
      });
      article.append(box);
    }
    for (let i = 0; i <= progress.step; i++) {
      draw(all[i]);
      if (held) progress.step = i;
    }
    place();
  }

  function open(lesson) {
    current = lesson;
    saved.current = lesson.slug;
    render(lesson);
    documents.code = CodeMirror.Doc(state(lesson).code, "text/x-go");
    documents.test = CodeMirror.Doc(lesson.test ?? "", "text/x-go");
    $("[data-tab=test]").hidden = !!lesson.scratch;
    $("[data-tab=code]").textContent = lesson.scratch ? "main.go" : "exercise.go";
    $("#run").textContent = lesson.scratch ? "Run" : "Run tests";
    $("#reset").textContent = "Start again";
    $("#result").replaceChildren();
    tab("code");
    view("read");
    menu(false);
    save();
    header();
    document.title = `${lesson.title} · Learn Go`;

    // Pick up at the step you had reached.
    const article = $("#lesson"), sections = article.querySelectorAll("section");
    if (sections.length > 1) sections[sections.length - 1].scrollIntoView();
    else article.scrollTop = 0;
  }

  /* Around the page */

  function menu(show) {
    $("#lessons").hidden = !show;
    $("#menu").setAttribute("aria-expanded", show);
  }

  function header() {
    const done = lessons.filter((lesson) => saved.lessons[lesson.slug]?.done).length;
    const planned = course.parts.reduce((sum, part) => sum + part.lessons.length + (part.soon?.length ?? 0), 0);
    $("#meter i").style.width = `${(done / planned) * 100}%`;
    $("#meter").setAttribute("aria-label", `${done} of ${planned} lessons done`);
    $("#meter").title = `${done} of ${planned} lessons done`;
    $("#words b").textContent = `${saved.words.length}/${Object.keys(KEYWORDS).length}`;

    const entry = (lesson) => {
      const button = el("button", { onclick: () => open(lesson) }, el("i", { textContent: saved.lessons[lesson.slug]?.done ? "✓" : "" }), lesson.title);
      if (lesson === current) button.setAttribute("aria-current", "page");
      return button;
    };
    const parts = course.parts.flatMap((part) => [
      el("h2", { textContent: part.title }), ...part.lessons.map(entry), ...(part.soon ?? []).map((title) => el("p", { textContent: `${title} (coming)` })),
    ]);
    $("#lessons").replaceChildren(...parts, el("h2", { textContent: "Play" }), entry(scratchpad));
  }

  function panel(...content) {
    $("#panel > div").replaceChildren(...content);
    $("#panel").showModal();
  }

  function keywords() {
    const rows = Object.entries(KEYWORDS).map(([word, meaning]) => `<tr><td>${saved.words.includes(word) ? "✓" : ""}</td><td><code>${word}</code></td><td>${escape(meaning)}</td></tr>`);
    panel(
      el("h2", { textContent: `${saved.words.length} of ${rows.length} keywords used` }),
      el("p", { textContent: "These are all the keywords in Go. One gets a tick when you type it in an exercise that passes." }),
      el("table", { innerHTML: rows.join("") }),
    );
  }

  function cheats() {
    const find = el("input", { id: "find-cheat", type: "search", placeholder: "Search, such as foreach", ariaLabel: "Search PHP or Go" }), table = el("table");
    const draw = () => {
      const rows = CHEATS.filter((row) => row.join(" ").toLowerCase().includes(find.value.trim().toLowerCase()));
      table.innerHTML = rows.length ? rows.map(([php, go]) => `<tr><td><code>${paint(php, "php")}</code></td><td><code>${paint(go, "go")}</code></td></tr>`).join("") : "<tr><td>Nothing matches that.</td></tr>";
    };
    find.oninput = draw;
    draw();
    panel(el("h2", { textContent: "PHP to Go" }), find, table);
    find.focus();
  }

  function backup() {
    const text = el("textarea", { id: "backup-text", value: JSON.stringify(saved), ariaLabel: "Your progress" }), status = el("p");
    const copy = async () => {
      try { await navigator.clipboard.writeText(text.value); status.textContent = "Copied."; } catch { text.select(); status.textContent = "Press Ctrl+C to copy."; }
    };
    const restore = () => {
      try {
        const data = JSON.parse(text.value);
        if (data.version !== 1 || typeof data.lessons !== "object") throw new Error("not a backup");
        saved = { ...blank(), ...data };
        save();
        location.reload();
      } catch {
        status.textContent = "That isn't a Learn Go backup, so nothing changed.";
      }
    };
    panel(
      el("h2", { textContent: "Backup" }),
      el("p", { textContent: "This is all your code and progress. Copy it somewhere safe. To move to another browser, paste it there and press Restore." }),
      text, el("p", {}, el("button", { textContent: "Copy", onclick: copy }), " ", el("button", { textContent: "Restore", onclick: restore })), status,
    );
  }

  function reset({ target }) {
    if (target.textContent === "Start again") {
      target.textContent = "Sure? This clears your code";
      setTimeout(() => { target.textContent = "Start again"; }, 4000);
      return;
    }
    tab("code");
    documents.code.setValue(current.starter);
    target.textContent = "Start again";
  }

  for (const button of $$("#tabs button")) button.onclick = () => tab(button.dataset.tab);
  for (const button of $$("#views button")) button.onclick = () => view(button.dataset.view);
  $("#menu").onclick = () => menu($("#lessons").hidden);
  $("#words").onclick = keywords;
  $("#level").onclick = () => panel(...sheet(course.parts));
  $("#cheats").onclick = cheats;
  $("#backup").onclick = backup;
  $("#run").onclick = run;
  $("#tidy").onclick = tidy;
  $("#reset").onclick = reset;
  addEventListener("pagehide", save);

  open([...lessons, scratchpad].find(({ slug }) => slug === saved.current) ?? lessons[0]);
  golang.load(course.assets).catch(() => {});
})().catch((error) => {
  document.querySelector("#lesson").textContent = `The course couldn't start: ${error.message}`;
});
