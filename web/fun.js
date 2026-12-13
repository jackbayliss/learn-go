"use strict";
// Points, levels, streaks, and the gopher who watches you work.
const LEVELS = [[0, "Tourist"], [100, "Reader"], [300, "Tinkerer"], [700, "Writer"], [1300, "Builder"], [2000, "Gopher"], [3000, "Framework author"]];

const SAYS = {
  right: ["Yes!", "Nice one.", "Got it.", "Easy for you.", "That's the one."],
  wrong: ["Good one to get wrong.", "Go got you. It gets everyone.", "Now you'll remember it.", "That one's sneaky."],
  broken: ["Read the first error. Only the first.", "The line number is your friend.", "Errors are just Go being chatty.", "Nearly. Have another look."],
  done: ["Look at you go!", "That was real Go.", "Ship it!", "You wrote that."],
  hello: ["Ready when you are.", "Let's write some Go.", "Good to see you."],
};

const fun = ({ el, saved, save }) => {
  const face = document.querySelector("#gopher"), bubble = document.querySelector("#says"), badge = document.querySelector("#level");
  const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const day = (ago = 0) => new Date(Date.now() - ago * 864e5).toLocaleDateString("en-CA");
  let quiet;

  const total = () => Object.values(saved().points).reduce((sum, points) => sum + points, 0);
  const level = (points) => LEVELS.findLastIndex(([needed]) => points >= needed);

  function draw() {
    const points = total();
    badge.replaceChildren(LEVELS[level(points)][1], " ", el("b", { textContent: points }));
  }

  function say(words, mood) {
    face.dataset.mood = mood;
    face.classList.remove("hop");
    void face.getBoundingClientRect();
    face.classList.add("hop");
    bubble.textContent = words;
    bubble.hidden = false;
    clearTimeout(quiet);
    quiet = setTimeout(() => { bubble.hidden = true; face.dataset.mood = ""; }, 3500);
  }

  const pick = (kind) => SAYS[kind][Math.floor(Math.random() * SAYS[kind].length)];

  function confetti() {
    if (calm) return;
    const colours = ["#00add8", "#fddd00", "#ce3262", "#5dc9e2", "#1c7a43"];
    const pieces = Array.from({ length: 70 }, (_, i) => el("i", { style: `left:${Math.random() * 100}%;background:${colours[i % colours.length]};animation-delay:${Math.random() * 0.4}s;--spin:${Math.random() * 900 - 450}deg;--drift:${Math.random() * 200 - 100}px` }));
    const sky = el("div", { className: "confetti", ariaHidden: "true" }, ...pieces);
    document.body.append(sky);
    setTimeout(() => sky.remove(), 3200);
  }

  // win gives points for something the first time you get it right.
  function win(id, points, kind = "right") {
    const data = saved();
    if (data.points[id]) return;
    const before = level(total());
    data.points[id] = points;
    data.run++;
    if (data.day !== day()) {
      data.days = data.day === day(1) ? data.days + 1 : 1;
      data.day = day();
    }
    save();
    draw();

    const now = level(total());
    if (kind === "done" || now > before) confetti();
    if (now > before) say(`Level up! You're a ${LEVELS[now][1]}.`, "happy");
    else if (kind !== "done" && data.run >= 3 && data.run % 3 === 0) say(`${data.run} in a row! +${points}`, "happy");
    else say(`${pick(kind)} +${points}`, "happy");
  }

  function miss(kind = "wrong") {
    if (kind === "wrong") saved().run = 0;
    say(pick(kind), "hmm");
  }

  // sheet lists your levels and what finishing each part gets you.
  function sheet(parts) {
    const data = saved(), points = total(), now = level(points), next = LEVELS[now + 1];
    return [
      el("h2", { textContent: `${LEVELS[now][1]}, ${points} points` }),
      el("p", { textContent: next ? `${next[0] - points} more to become a ${next[1]}.` : "That's the top level." }),
      el("p", { textContent: data.days > 1 && [day(), day(1)].includes(data.day) ? `You've learned something ${data.days} days in a row.` : "Come back tomorrow to start a streak." }),
      el("h3", { textContent: "Badges" }),
      el("ul", { className: "badges" }, ...parts.map((part) => {
        const done = part.lessons.filter((lesson) => data.lessons[lesson.slug]?.done).length, won = !part.soon?.length && part.lessons.length > 0 && done === part.lessons.length;
        return el("li", { className: won ? "won" : "" }, el("b", { textContent: part.title }), el("span", { textContent: won ? `✓ ${part.win}` : `${part.win} (${done} of ${part.lessons.length + (part.soon?.length ?? 0)})` }));
      })),
    ];
  }

  draw();
  face.onclick = () => say(pick("hello"), "happy");
  return { win, miss, sheet };
};
