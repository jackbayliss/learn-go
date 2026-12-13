// Plain-English notes: what each keyword means, and what common errors want.
"use strict";

const KEYWORDS = {
  package: "The first line of every file. Like a PHP namespace, but one folder is one package.",
  import: "Brings in another package. Like use, but for the whole package.",
  func: "Declares a function or a method. Like function.",
  return: "Sends back a value, or several.",
  var: "Declares a variable. Without a value it starts at its zero value.",
  const: "A value fixed when the code compiles. Like const.",
  if: "Runs code when something is true. No brackets needed around the condition.",
  else: "The other branch of an if.",
  switch: "Picks one case. It stops by itself, so no break needed.",
  case: "One option in a switch or a select.",
  default: "What a switch or select does when nothing else matches.",
  fallthrough: "Carries on into the next case, as PHP does when you forget break. Rare.",
  for: "The only loop. It also does the job of while and foreach.",
  range: "Steps through a slice, map, string, channel or number. Like foreach.",
  break: "Leaves a loop, switch or select early.",
  continue: "Skips to the next turn of a loop.",
  goto: "Jumps to a label in the same function. You can go years without it.",
  type: "Names a new type, such as a struct or an interface.",
  struct: "A group of named fields. Like a class with only properties.",
  map: "Keys and values. Like an associative array with fixed types.",
  interface: "A list of methods. Any type that has them fits, with no implements.",
  defer: "Runs a call when the function ends. Like finally.",
  go: "Starts a function at the same time as the rest of your code.",
  chan: "A channel: a pipe that passes values between goroutines.",
  select: "Waits for whichever channel is ready first.",
};

// The first pattern that matches a compiler error gives its note. $1 and $2
// stand for what the pattern caught.
const ERRORS = [
  [/declared and not used: (\w+)/, "You made <code>$1</code> but never used it. PHP ignores that, but Go won't compile. Use it or delete it."],
  [/"([^"]+)" imported and not used/, "You imported <code>$1</code> but never used it. Use it, or delete the import."],
  [/undefined: \w+\.([a-z]\w*)|name (\w+) not exported/, "That package has nothing public called <code>$1$2</code>. Public names start with a capital, such as <code>fmt.Println</code>."],
  [/undefined: while/, "Go has no <code>while</code>. Use <code>for</code> with a condition: <code>for money &gt; 0 {</code>."],
  [/undefined: (\w+)/, "Go can't find anything called <code>$1</code>. Check the spelling and capitals. If it's a package, such as <code>strings</code>, import it at the top."],
  [/no new variables on left side of :=/, "<code>:=</code> makes a new variable, but this one already exists. Use <code>=</code> to change it."],
  [/missing return/, "The function promises to return something, but it can reach the end without doing so."],
  [/not enough return values|too many return values/, "The number of values you return doesn't match the function's first line."],
  [/cannot use .*string.* as int /, "That's text where Go wants a number. Go never converts for you. <code>strconv.Atoi</code> turns text into a number."],
  [/does not implement .*method (\w+) has pointer receiver/, "<code>$1</code> belongs to the pointer type. Pass <code>&amp;value</code> instead of the value."],
  [/does not implement .*missing method (\w+)/, "The interface asks for a method called <code>$1</code>, and this type doesn't have it."],
  [/cannot use .* as (\S+) value/, "The types don't match. Go wants a <code>$1</code> here and never converts for you."],
  [/mismatched types (.+?) and ([^)]+)\)/, "You can't mix <code>$1</code> and <code>$2</code>. Convert one first, such as <code>float64(n)</code>."],
  [/assignment mismatch: (\d+) variables? but .* returns? (\d+)/, "The right side gives $2 values, but you're catching $1. Use <code>_</code> for one you don't need."],
  [/has no field or method (\w+)/, "There's no <code>$1</code> on this type. Check the spelling. Capitals matter."],
  [/non-boolean condition/, "Go conditions must be true or false. Nothing is truthy or falsy, so compare it: <code>n != 0</code> or <code>s != \"\"</code>."],
  [/non-declaration statement outside function body/, "Only declarations can sit outside a function. <code>:=</code> only works inside one, so use <code>var</code> here."],
  [/append\(.*is not used/, "<code>append</code> gives back the longer slice, so keep it: <code>names = append(names, name)</code>."],
  [/is not used/, "This works something out and then ignores the answer. Keep it in a variable, or delete it."],
  [/unexpected (?:keyword )?else/, "<code>else</code> has to be on the same line as the <code>}</code> before it: <code>} else {</code>."],
  [/unexpected =/, "Go has no <code>===</code>. Use <code>==</code>, which is already strict."],
  [/unexpected name true|unexpected .* at end of statement/, "Go expected this line to have finished. Join text with <code>+</code>, and use <code>for</code> where PHP has <code>while</code>."],
  [/unexpected newline|unexpected semicolon/, "A line ended too early. An opening <code>{</code> must be on the same line, and a list split over lines needs a comma after its last item."],
  [/(?:more than one character in|illegal) rune literal/, "Single quotes are for one character. Use double quotes for text."],
  [/(?:invalid|illegal) character U\+0024/, "Go variables don't start with <code>$</code>."],
  [/unexpected (?:->|=>|>)/, "Go uses a dot: <code>user.Name</code>, not <code>user-&gt;name</code>."],
  [/could not import (\S+)/, "The course doesn't include a package called <code>$1</code>. Check the spelling."],
  [/syntax error|expected /, "Go couldn't read this line. Look for a missing bracket, comma or quote, here or on the line above."],
];

// The same, for programs that compile and then crash.
const CRASHES = [
  [/index out of range \[(-?\d+)\] with length (\d+)/, "You asked for position $1, but the length is $2. Positions start at 0."],
  [/nil pointer dereference/, "You used a pointer that points at nothing. It's Go's version of calling a method on null."],
  [/assignment to entry in nil map/, "The map was never created. Make it first, such as <code>map[string]int{}</code>."],
  [/all goroutines are asleep/, "Everything is waiting for something else, so nothing can happen. Check each channel has both a sender and a receiver."],
  [/integer divide by zero/, "Something was divided by zero."],
  [/interface conversion/, "A type assertion guessed the wrong type. Use <code>value, ok := x.(T)</code> to check first."],
];
