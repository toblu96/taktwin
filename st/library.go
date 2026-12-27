package st

import "strings"

// Entry describes a function block or function that the soft PLC brings, for the program
// editor's help, its completion and its hover: what it does, its inputs and outputs, what is
// good to know about it, an example, and for blocks that work over time a timing diagram.
type Entry struct {
	// Name is how a program writes it, such as TON. A_TO_B stands for all the conversions.
	Name string `json:"name"`
	// Kind is "fb" for a function block, "function" for a function.
	Kind string `json:"kind"`
	// Group is where the help lists it, such as Timers.
	Group string `json:"group"`
	// Library is the CODESYS library it comes from: Standard or Util.
	Library string `json:"library"`
	// Summary is one short line, for lists and completion.
	Summary string `json:"summary"`
	// Text says what it does, in a few sentences.
	Text string `json:"text"`
	// Call is how a function is called, such as SEL(G, IN0, IN1).
	Call string `json:"call,omitempty"`
	// Pins are a block's inputs and outputs, or a function's inputs and its result.
	Pins []Pin `json:"pins"`
	// Notes are what is good to know: what is easily missed.
	Notes []string `json:"notes,omitempty"`
	// Example is a short piece of code that uses it.
	Example string `json:"example"`
	// See names related entries.
	See []string `json:"see,omitempty"`
	// Words are more words the search finds it by, such as delay.
	Words string `json:"words,omitempty"`
	// Diagram shows how its outputs follow its inputs over time.
	Diagram *Diagram `json:"diagram,omitempty"`
}

// Pin is an input or output of a function block, or an input or the result of a function.
type Pin struct {
	Name string `json:"name"`
	// Type is its type, or for a function that takes several what it takes, such as number.
	Type string `json:"type"`
	// Dir is "in", "out", or "result" for the value a function gives.
	Dir  string `json:"dir"`
	Text string `json:"text"`
	// Also is the name IEC 61131-3 gives the input, where it differs, such as R for RESET.
	Also string `json:"also,omitempty"`
}

// Library lists the function blocks and functions of the soft PLC in the order the help
// shows them, with the timing diagrams drawn by running the blocks themselves.
func Library() []Entry {
	out := make([]Entry, 0, len(library))
	for _, e := range library {
		if s, ok := diagrams[e.Name]; ok {
			e.Diagram = s.run()
		}
		out = append(out, e)
	}
	return out
}

func in(name, t, text string) Pin  { return Pin{Name: name, Type: t, Dir: "in", Text: text} }
func out(name, t, text string) Pin { return Pin{Name: name, Type: t, Dir: "out", Text: text} }
func result(name, t, text string) Pin {
	return Pin{Name: name, Type: t, Dir: "result", Text: text}
}
func also(p Pin, iec string) Pin { p.Also = iec; return p }

// timerNote is said of every timer.
const timerNote = "Call it in every cycle, also while IN is off: a timer that is not called does not see IN change."

// The groups of the help, in their order.
const (
	gTimers   = "Timers"
	gEdges    = "Edges"
	gCounters = "Counters"
	gFlip     = "Flip-flops"
	gSignals  = "Signals"
	gNumbers  = "Numbers"
	gChoosing = "Choosing a value"
	gBits     = "Bits"
	gStrings  = "Strings"
	gConvert  = "Conversions"
	gOps      = "Operators"
)

var library = []Entry{
	{
		Name: "TON", Kind: "fb", Group: gTimers, Library: "Standard",
		Summary: "On delay: Q on once IN has been on for PT",
		Text:    "On delay. Q switches on once IN has been on for PT, and off as soon as IN goes off. ET says how long IN has been on, up to PT.",
		Pins: []Pin{
			in("IN", "BOOL", "Turning on starts the delay; turning off stops it and sets ET back to 0."),
			in("PT", "TIME", "The delay, such as T#2S."),
			out("Q", "BOOL", "On once IN has been on for PT; off while IN is off."),
			out("ET", "TIME", "How long IN has been on, up to PT."),
		},
		Notes:   []string{timerNote, "Its time is the PLC's: it stops while the simulation is paused."},
		Example: "VAR\n\tdelay : TON;\nEND_VAR\ndelay(IN := start, PT := T#2S);\nlamp := delay.Q;",
		See:     []string{"TOF", "TP"},
		Words:   "wait delay time on",
	},
	{
		Name: "TOF", Kind: "fb", Group: gTimers, Library: "Standard",
		Summary: "Off delay: Q stays on for PT after IN goes off",
		Text:    "Off delay. Q is on as soon as IN is, and stays on for PT after IN goes off. ET says how long IN has been off, up to PT.",
		Pins: []Pin{
			in("IN", "BOOL", "Turning on switches Q on and sets ET back to 0; turning off starts the delay."),
			in("PT", "TIME", "How long Q stays on after IN goes off."),
			out("Q", "BOOL", "On while IN is on, and for PT after."),
			out("ET", "TIME", "How long IN has been off, up to PT."),
		},
		Notes:   []string{timerNote, "IN on again within PT keeps Q on and starts the delay afresh the next time IN goes off."},
		Example: "VAR\n\tafterRun : TOF;\nEND_VAR\n// The fan runs on for 5 s after the motor stops.\nafterRun(IN := motor, PT := T#5S);\nfan := afterRun.Q;",
		See:     []string{"TON", "TP"},
		Words:   "delay time off run on",
	},
	{
		Name: "TP", Kind: "fb", Group: gTimers, Library: "Standard",
		Summary: "Pulse: Q is on for PT from a rising edge of IN",
		Text:    "Pulse. When IN turns on, Q is on for exactly PT, however long IN stays on. ET counts the pulse's time.",
		Pins: []Pin{
			in("IN", "BOOL", "Turning on starts a pulse, unless one is running."),
			in("PT", "TIME", "How long the pulse lasts."),
			out("Q", "BOOL", "On for PT from the moment IN turns on."),
			out("ET", "TIME", "How long the pulse has run, up to PT. It stays at PT until IN goes off."),
		},
		Notes:   []string{timerNote, "IN turning on again during a pulse does not make it longer."},
		Example: "VAR\n\tpush : TP;\nEND_VAR\n// The cylinder pushes for 0.5 s on each press.\npush(IN := button, PT := T#500MS);\ncylinder := push.Q;",
		See:     []string{"TON", "R_TRIG"},
		Words:   "pulse time one shot",
	},
	{
		Name: "R_TRIG", Kind: "fb", Group: gEdges, Library: "Standard",
		Summary: "On for one cycle when CLK turns on",
		Text:    "Rising edge. Q is on for one cycle when CLK turns on, and off the rest of the time: something happens once, not as long as CLK is on.",
		Pins: []Pin{
			in("CLK", "BOOL", "The signal whose rising edge is wanted."),
			out("Q", "BOOL", "On in the cycle CLK turns on, off in every other."),
		},
		Notes: []string{
			"Call it in every cycle: an edge is seen by comparing CLK with the call before.",
			"Read Q in the same cycle, right after the call: in the next one it is off again.",
			"Each place that needs an edge needs an instance of its own.",
		},
		Example: "VAR\n\tpressed : R_TRIG;\nEND_VAR\npressed(CLK := button);\nIF pressed.Q THEN\n\tcount := count + 1;\nEND_IF",
		See:     []string{"F_TRIG", "CTU"},
		Words:   "edge rising positive once flank",
	},
	{
		Name: "F_TRIG", Kind: "fb", Group: gEdges, Library: "Standard",
		Summary: "On for one cycle when CLK turns off",
		Text:    "Falling edge. Q is on for one cycle when CLK turns off, and off the rest of the time.",
		Pins: []Pin{
			in("CLK", "BOOL", "The signal whose falling edge is wanted."),
			out("Q", "BOOL", "On in the cycle CLK turns off, off in every other."),
		},
		Notes: []string{
			"Call it in every cycle: an edge is seen by comparing CLK with the call before.",
			"It gives no edge in the first cycle, even when CLK starts off.",
		},
		Example: "VAR\n\tleft : F_TRIG;\nEND_VAR\n// A part has left the sensor.\nleft(CLK := partAtEnd);\nIF left.Q THEN\n\tstep := 20;\nEND_IF",
		See:     []string{"R_TRIG"},
		Words:   "edge falling negative once flank",
	},
	{
		Name: "CTU", Kind: "fb", Group: gCounters, Library: "Standard",
		Summary: "Counts up on each rising edge of CU",
		Text:    "Counts up. Each time CU turns on, CV goes up by 1, and Q is on once CV has reached PV. RESET sets CV back to 0.",
		Pins: []Pin{
			in("CU", "BOOL", "Each rising edge counts one."),
			also(in("RESET", "BOOL", "Sets CV to 0 while it is on, and counting waits."), "R"),
			in("PV", "INT", "The number to count to."),
			out("Q", "BOOL", "On while CV ≥ PV."),
			out("CV", "INT", "The count so far."),
		},
		Notes: []string{
			"CU counts its edges by itself: give it the signal, not an R_TRIG.",
			"CV goes on counting past PV, up to 32767.",
		},
		Example: "VAR\n\tparts : CTU;\nEND_VAR\nparts(CU := atScanner, RESET := reset, PV := 10);\nboxFull := parts.Q;",
		See:     []string{"CTD", "CTUD"},
		Words:   "count counter up number",
	},
	{
		Name: "CTD", Kind: "fb", Group: gCounters, Library: "Standard",
		Summary: "Counts down from PV on rising edges of CD",
		Text:    "Counts down. LOAD sets CV to PV, each time CD turns on CV goes down by 1, and Q is on once CV has reached 0.",
		Pins: []Pin{
			in("CD", "BOOL", "Each rising edge counts one down."),
			also(in("LOAD", "BOOL", "Sets CV to PV while it is on."), "LD"),
			in("PV", "INT", "The number LOAD starts from."),
			out("Q", "BOOL", "On while CV ≤ 0."),
			out("CV", "INT", "What is left."),
		},
		Notes: []string{
			"CV starts at 0, so Q is on until LOAD is given once.",
			"CV goes on counting below 0, down to -32768.",
		},
		Example: "VAR\n\tleft : CTD;\nEND_VAR\nleft(CD := partOut, LOAD := refill, PV := 8);\nmagazineEmpty := left.Q;",
		See:     []string{"CTU", "CTUD"},
		Words:   "count counter down number",
	},
	{
		Name: "CTUD", Kind: "fb", Group: gCounters, Library: "Standard",
		Summary: "Counts up and down",
		Text:    "Counts up and down. Rising edges of CU count up and of CD down. RESET sets CV to 0 and LOAD to PV. QU says CV has reached PV, QD that it has reached 0.",
		Pins: []Pin{
			in("CU", "BOOL", "Each rising edge counts one up."),
			in("CD", "BOOL", "Each rising edge counts one down."),
			also(in("RESET", "BOOL", "Sets CV to 0; it wins over LOAD."), "R"),
			also(in("LOAD", "BOOL", "Sets CV to PV."), "LD"),
			in("PV", "INT", "The number QU waits for, and LOAD sets."),
			out("QU", "BOOL", "On while CV ≥ PV."),
			out("QD", "BOOL", "On while CV ≤ 0."),
			out("CV", "INT", "The count."),
		},
		Notes:   []string{"An edge of CU and of CD in the same cycle cancel each other out."},
		Example: "VAR\n\tbuffer : CTUD;\nEND_VAR\n// Parts on the belt: in at the start, out at the end.\nbuffer(CU := partIn, CD := partOut,\n\tRESET := reset, PV := 5);\nbeltFull := buffer.QU;\nbeltEmpty := buffer.QD;",
		See:     []string{"CTU", "CTD"},
		Words:   "count counter up down number buffer",
	},
	{
		Name: "SR", Kind: "fb", Group: gFlip, Library: "Standard",
		Summary: "Remembers a signal: set wins over reset",
		Text:    "Flip-flop. SET1 switches Q1 on, RESET switches it off, and in between Q1 keeps its value. With both on, Q1 is on: set wins.",
		Pins: []Pin{
			also(in("SET1", "BOOL", "Switches Q1 on. It wins over RESET."), "S1"),
			also(in("RESET", "BOOL", "Switches Q1 off, unless SET1 is on."), "R"),
			out("Q1", "BOOL", "On from SET1 until RESET."),
		},
		Notes:   []string{"Use it where on must win, such as a fault that must stay shown while it is there."},
		Example: "VAR\n\tfault : SR;\nEND_VAR\nfault(SET1 := overload, RESET := acknowledge);\nredLamp := fault.Q1;",
		See:     []string{"RS"},
		Words:   "flip flop bistable latch remember memory set reset hold",
	},
	{
		Name: "RS", Kind: "fb", Group: gFlip, Library: "Standard",
		Summary: "Remembers a signal: reset wins over set",
		Text:    "Flip-flop. SET switches Q1 on, RESET1 switches it off, and in between Q1 keeps its value. With both on, Q1 is off: reset wins.",
		Pins: []Pin{
			also(in("SET", "BOOL", "Switches Q1 on, unless RESET1 is on."), "S"),
			also(in("RESET1", "BOOL", "Switches Q1 off. It wins over SET."), "R1"),
			out("Q1", "BOOL", "On from SET until RESET1."),
		},
		Notes:   []string{"Use it where off must win, such as a motor that a stop button must stop even while start is pressed."},
		Example: "VAR\n\tmotor : RS;\nEND_VAR\nmotor(SET := startButton,\n\tRESET1 := NOT stopButton);\nbeltMotor := motor.Q1;",
		See:     []string{"SR"},
		Words:   "flip flop bistable latch remember memory set reset hold",
	},
	{
		Name: "BLINK", Kind: "fb", Group: gSignals, Library: "Util",
		Summary: "Switches OUT off and on, again and again",
		Text:    "Switches OUT off and on while ENABLE is on: off for TIMELOW, then on for TIMEHIGH, again and again. Made for a lamp that flashes.",
		Pins: []Pin{
			in("ENABLE", "BOOL", "On: OUT blinks. Off: OUT stops and keeps its value."),
			in("TIMELOW", "TIME", "How long OUT is off each time."),
			in("TIMEHIGH", "TIME", "How long OUT is on each time."),
			out("OUT", "BOOL", "Starts off, then switches between off and on."),
		},
		Notes: []string{
			"250 ms for both times makes 2 Hz: two flashes a second.",
			"It keeps its rhythm whatever the cycle time: OUT switches in the first cycle after its time is up.",
			"OUT stays as it is when ENABLE goes off: to have the lamp off, write lamp := flash.OUT AND fault.",
		},
		Example: "VAR\n\tflash : BLINK;\nEND_VAR\nflash(ENABLE := fault,\n\tTIMELOW := T#250MS, TIMEHIGH := T#250MS);\nlamp := flash.OUT AND fault;",
		See:     []string{"TON", "TP"},
		Words:   "blink flash flashing lamp frequency clock pulse",
	},

	// Numbers.
	{
		Name: "ABS", Kind: "function", Group: gNumbers, Library: "Standard", Call: "ABS(IN)",
		Summary: "A number without its sign",
		Text:    "Gives a number without its sign: ABS(-3) is 3.",
		Pins:    []Pin{in("IN", "number", "Any number."), result("ABS", "number", "IN without its sign, of the same type.")},
		Example: "deviation := ABS(actual - target);",
		Words:   "absolute magnitude positive",
	},
	{
		Name: "SQRT", Kind: "function", Group: gNumbers, Library: "Standard", Call: "SQRT(IN)",
		Summary: "The square root",
		Text:    "Gives the square root of a number.",
		Pins:    []Pin{in("IN", "number", "A number of 0 or more."), result("SQRT", "REAL", "The square root, as a REAL, or an LREAL for an integer or LREAL.")},
		Notes:   []string{"The root of a negative number is not a number (NaN)."},
		Example: "distance := SQRT(dx * dx + dy * dy);",
		See:     []string{"EXPT"},
		Words:   "root square",
	},
	{
		Name: "EXPT", Kind: "function", Group: gNumbers, Library: "Standard", Call: "EXPT(IN1, IN2)",
		Summary: "A number to the power of another",
		Text:    "Gives IN1 to the power of IN2, as IN1 ** IN2 does.",
		Pins:    []Pin{in("IN1", "number", "The base."), in("IN2", "number", "The exponent."), result("EXPT", "number", "IN1 to the power of IN2.")},
		Example: "area := EXPT(radius, 2) * 3.14159;",
		See:     []string{"SQRT", "EXP"},
		Words:   "power exponent",
	},
	{
		Name: "LN", Kind: "function", Group: gNumbers, Library: "Standard", Call: "LN(IN)",
		Summary: "The natural logarithm",
		Text:    "Gives the natural logarithm of a number, to the base e.",
		Pins:    []Pin{in("IN", "number", "A number greater than 0."), result("LN", "REAL", "Its logarithm.")},
		Example: "x := LN(ratio);",
		See:     []string{"LOG", "EXP"},
		Words:   "logarithm natural",
	},
	{
		Name: "LOG", Kind: "function", Group: gNumbers, Library: "Standard", Call: "LOG(IN)",
		Summary: "The logarithm to the base 10",
		Text:    "Gives the logarithm of a number to the base 10: LOG(1000) is 3.",
		Pins:    []Pin{in("IN", "number", "A number greater than 0."), result("LOG", "REAL", "Its logarithm.")},
		Example: "decibel := 20 * LOG(ratio);",
		See:     []string{"LN"},
		Words:   "logarithm decimal",
	},
	{
		Name: "EXP", Kind: "function", Group: gNumbers, Library: "Standard", Call: "EXP(IN)",
		Summary: "e to the power of a number",
		Text:    "Gives e, about 2.718, to the power of a number.",
		Pins:    []Pin{in("IN", "number", "The exponent."), result("EXP", "REAL", "e to the power of IN.")},
		Example: "y := EXP(-t / tau);",
		See:     []string{"LN", "EXPT"},
		Words:   "exponential power",
	},
	trig("SIN", "The sine of an angle", "Gives the sine of an angle in radians.", "angle", "y := r * SIN(angle);", "sine angle trigonometry"),
	trig("COS", "The cosine of an angle", "Gives the cosine of an angle in radians.", "angle", "x := r * COS(angle);", "cosine angle trigonometry"),
	trig("TAN", "The tangent of an angle", "Gives the tangent of an angle in radians.", "angle", "slope := TAN(angle);", "tangent angle trigonometry"),
	trig("ASIN", "The angle of a sine", "Gives the angle, in radians, whose sine is IN, from -π/2 to π/2.", "sine", "angle := ASIN(y / r);", "arc sine angle trigonometry"),
	trig("ACOS", "The angle of a cosine", "Gives the angle, in radians, whose cosine is IN, from 0 to π.", "cosine", "angle := ACOS(x / r);", "arc cosine angle trigonometry"),
	trig("ATAN", "The angle of a tangent", "Gives the angle, in radians, whose tangent is IN, from -π/2 to π/2.", "tangent", "angle := ATAN(dy / dx);", "arc tangent angle trigonometry"),
	{
		Name: "TRUNC", Kind: "function", Group: gNumbers, Library: "Standard", Call: "TRUNC(IN)",
		Summary: "A REAL without the part after the point",
		Text:    "Cuts off the part after the point: TRUNC(2.7) is 2 and TRUNC(-2.7) is -2. A_TO_B conversions round instead.",
		Pins:    []Pin{in("IN", "REAL", "A REAL or LREAL."), result("TRUNC", "DINT", "The whole part.")},
		Notes:   []string{"TRUNC_INT, TRUNC_DINT and the other TRUNC_ with an integer type give that type."},
		Example: "wholeMetres := TRUNC(position);",
		See:     []string{"A_TO_B"},
		Words:   "truncate cut whole integer round",
	},

	// Choosing a value.
	{
		Name: "SEL", Kind: "function", Group: gChoosing, Library: "Standard", Call: "SEL(G, IN0, IN1)",
		Summary: "One of two values, by a BOOL",
		Text:    "Chooses between two values: IN0 while G is FALSE, IN1 while G is TRUE.",
		Pins: []Pin{
			in("G", "BOOL", "Which value: FALSE for IN0, TRUE for IN1."),
			in("IN0", "any", "The value while G is FALSE."),
			in("IN1", "any", "The value while G is TRUE."),
			result("SEL", "any", "The chosen value."),
		},
		Notes:   []string{"Only the chosen value is worked out."},
		Example: "speed := SEL(slow, 100, 30);",
		See:     []string{"MUX", "LIMIT"},
		Words:   "select choose if either",
	},
	{
		Name: "MAX", Kind: "function", Group: gChoosing, Library: "Standard", Call: "MAX(IN1, IN2, …)",
		Summary: "The largest of its inputs",
		Text:    "Gives the largest of two or more values.",
		Pins:    []Pin{in("IN1, IN2, …", "number", "Two or more numbers or times."), result("MAX", "number", "The largest.")},
		Example: "level := MAX(sensorA, sensorB);",
		See:     []string{"MIN", "LIMIT"},
		Words:   "maximum largest biggest highest",
	},
	{
		Name: "MIN", Kind: "function", Group: gChoosing, Library: "Standard", Call: "MIN(IN1, IN2, …)",
		Summary: "The smallest of its inputs",
		Text:    "Gives the smallest of two or more values.",
		Pins:    []Pin{in("IN1, IN2, …", "number", "Two or more numbers or times."), result("MIN", "number", "The smallest.")},
		Example: "wait := MIN(remaining, T#5S);",
		See:     []string{"MAX", "LIMIT"},
		Words:   "minimum smallest lowest",
	},
	{
		Name: "LIMIT", Kind: "function", Group: gChoosing, Library: "Standard", Call: "LIMIT(MN, IN, MX)",
		Summary: "A value kept between two limits",
		Text:    "Keeps a value between two limits: IN where it lies between them, MN where it is below, MX where it is above.",
		Pins: []Pin{
			in("MN", "number", "The lower limit."),
			in("IN", "number", "The value."),
			in("MX", "number", "The upper limit."),
			result("LIMIT", "number", "IN, kept between MN and MX."),
		},
		Example: "setpoint := LIMIT(0, wanted, 1000);",
		See:     []string{"MIN", "MAX"},
		Words:   "clamp limit bound range",
	},
	{
		Name: "MUX", Kind: "function", Group: gChoosing, Library: "Standard", Call: "MUX(K, IN0, IN1, …)",
		Summary: "One of several values, by its number",
		Text:    "Chooses one of several values by its number: IN0 when K is 0, IN1 when K is 1, and so on.",
		Pins: []Pin{
			in("K", "integer", "The number of the value, from 0."),
			in("IN0, IN1, …", "any", "Two or more values."),
			result("MUX", "any", "The chosen value."),
		},
		Notes:   []string{"A K with no value to it stops the program with an error."},
		Example: "speed := MUX(gear, 0, 50, 100, 200);",
		See:     []string{"SEL"},
		Words:   "multiplexer select choose index",
	},

	// Bits.
	bitShift("SHL", "Shifts the bits to the left", "Shifts the bits of IN N places to the left; the bits that move out are lost and 0s come in on the right. SHL(2#0000_0101, 2) is 2#0001_0100.", "mask := SHL(BYTE#1, slot);", "shift left bits"),
	bitShift("SHR", "Shifts the bits to the right", "Shifts the bits of IN N places to the right; the bits that move out are lost and 0s come in on the left.", "high := SHR(word, 8);", "shift right bits"),
	bitShift("ROL", "Rotates the bits to the left", "Rotates the bits of IN N places to the left: the bits that move out on the left come back in on the right.", "pattern := ROL(pattern, 1);", "rotate left bits running light"),
	bitShift("ROR", "Rotates the bits to the right", "Rotates the bits of IN N places to the right: the bits that move out on the right come back in on the left.", "pattern := ROR(pattern, 1);", "rotate right bits running light"),

	// Strings.
	{
		Name: "LEN", Kind: "function", Group: gStrings, Library: "Standard", Call: "LEN(STR)",
		Summary: "Counts the characters of a string",
		Text:    "Gives how many characters a string has.",
		Pins:    []Pin{in("STR", "STRING", "The string."), result("LEN", "INT", "Its number of characters.")},
		Example: "IF LEN(code) = 0 THEN\n\tnoRead := TRUE;\nEND_IF",
		Words:   "length size characters",
	},
	{
		Name: "LEFT", Kind: "function", Group: gStrings, Library: "Standard", Call: "LEFT(STR, SIZE)",
		Summary: "The first characters of a string",
		Text:    "Gives the first SIZE characters of a string.",
		Pins:    []Pin{in("STR", "STRING", "The string."), in("SIZE", "INT", "How many characters."), result("LEFT", "STRING", "The start of STR.")},
		Example: "prefix := LEFT(code, 2);",
		See:     []string{"RIGHT", "MID"},
		Words:   "start beginning characters substring",
	},
	{
		Name: "RIGHT", Kind: "function", Group: gStrings, Library: "Standard", Call: "RIGHT(STR, SIZE)",
		Summary: "The last characters of a string",
		Text:    "Gives the last SIZE characters of a string.",
		Pins:    []Pin{in("STR", "STRING", "The string."), in("SIZE", "INT", "How many characters."), result("RIGHT", "STRING", "The end of STR.")},
		Example: "suffix := RIGHT(code, 3);",
		See:     []string{"LEFT", "MID"},
		Words:   "end characters substring",
	},
	{
		Name: "MID", Kind: "function", Group: gStrings, Library: "Standard", Call: "MID(STR, LEN, POS)",
		Summary: "Characters from the middle of a string",
		Text:    "Gives LEN characters of a string, from the character at POS. The first character is at 1.",
		Pins: []Pin{
			in("STR", "STRING", "The string."),
			in("LEN", "INT", "How many characters."),
			in("POS", "INT", "Where they start, from 1."),
			result("MID", "STRING", "The characters."),
		},
		Example: "part := MID(code, 2, 3); // 'B-17' gives '17'",
		See:     []string{"LEFT", "RIGHT", "FIND"},
		Words:   "middle characters substring",
	},
	{
		Name: "CONCAT", Kind: "function", Group: gStrings, Library: "Standard", Call: "CONCAT(STR1, STR2, …)",
		Summary: "Joins strings",
		Text:    "Joins two or more strings into one.",
		Pins:    []Pin{in("STR1, STR2, …", "STRING", "The strings, in order."), result("CONCAT", "STRING", "All of them, one after the other.")},
		Example: "text := CONCAT('Parcel ', code);",
		See:     []string{"INSERT"},
		Words:   "join append concatenate add",
	},
	{
		Name: "INSERT", Kind: "function", Group: gStrings, Library: "Standard", Call: "INSERT(STR1, STR2, POS)",
		Summary: "Puts a string into another",
		Text:    "Puts STR2 into STR1 after the character at POS: at 0 it comes first.",
		Pins: []Pin{
			in("STR1", "STRING", "The string to put into."),
			in("STR2", "STRING", "The string to put in."),
			in("POS", "INT", "After which character, from 0."),
			result("INSERT", "STRING", "STR1 with STR2 in it."),
		},
		Example: "text := INSERT('AC', 'B', 1); // 'ABC'",
		See:     []string{"CONCAT", "DELETE"},
		Words:   "insert add put",
	},
	{
		Name: "DELETE", Kind: "function", Group: gStrings, Library: "Standard", Call: "DELETE(STR, LEN, POS)",
		Summary: "Takes characters out of a string",
		Text:    "Takes LEN characters out of a string, from the character at POS. The first character is at 1.",
		Pins: []Pin{
			in("STR", "STRING", "The string."),
			in("LEN", "INT", "How many characters."),
			in("POS", "INT", "Where they start, from 1."),
			result("DELETE", "STRING", "STR without them."),
		},
		Example: "text := DELETE('A-17', 1, 2); // 'A17'",
		See:     []string{"INSERT", "REPLACE"},
		Words:   "remove delete cut",
	},
	{
		Name: "REPLACE", Kind: "function", Group: gStrings, Library: "Standard", Call: "REPLACE(STR1, STR2, LEN, POS)",
		Summary: "Puts a string in place of characters",
		Text:    "Takes LEN characters out of STR1 from POS, and puts STR2 in their place. The first character is at 1.",
		Pins: []Pin{
			in("STR1", "STRING", "The string."),
			in("STR2", "STRING", "What goes in."),
			in("LEN", "INT", "How many characters go out."),
			in("POS", "INT", "Where they start, from 1."),
			result("REPLACE", "STRING", "STR1 with STR2 in place of them."),
		},
		Example: "text := REPLACE('A-17', 'B', 1, 1); // 'B-17'",
		See:     []string{"DELETE", "INSERT", "FIND"},
		Words:   "replace substitute change",
	},
	{
		Name: "FIND", Kind: "function", Group: gStrings, Library: "Standard", Call: "FIND(STR1, STR2)",
		Summary: "Where a string is in another",
		Text:    "Gives where STR2 first appears in STR1, from 1, or 0 where it does not.",
		Pins: []Pin{
			in("STR1", "STRING", "The string to search."),
			in("STR2", "STRING", "The string to look for."),
			result("FIND", "INT", "Its place, from 1, or 0."),
		},
		Example: "IF FIND(code, 'A') > 0 THEN\n\tgate := 1;\nEND_IF",
		See:     []string{"MID", "REPLACE"},
		Words:   "search find position contains index",
	},

	// Conversions.
	{
		Name: "A_TO_B", Kind: "function", Group: gConvert, Library: "Standard", Call: "INT_TO_REAL(IN)",
		Summary: "Converts a value from one type to another",
		Text:    "Converts a value of one type to another: INT_TO_REAL, REAL_TO_INT, TIME_TO_DINT and every other pair of elementary types. TO_REAL and the other TO_ convert from whatever type IN has.",
		Pins:    []Pin{in("IN", "A", "The value, of the type before _TO_."), result("A_TO_B", "B", "The value in the type after _TO_.")},
		Notes: []string{
			"REAL to an integer rounds, a half to the even number: REAL_TO_INT(2.5) is 2 and 3.5 is 4. TRUNC cuts off instead.",
			"A TIME is in milliseconds: TIME_TO_DINT(T#2S) is 2000, and DINT_TO_TIME(500) is T#500MS.",
			"BOOL is 0 or 1, and any number but 0 converts to TRUE.",
			"An integer too large for the type it goes to wraps around: INT_TO_SINT(200) is -56.",
			"A string converts as it reads: STRING_TO_INT('42') is 42, and INT_TO_STRING(42) is '42'.",
		},
		Example: "speedReal := INT_TO_REAL(speed) * 0.1;\nwaited := TIME_TO_DINT(delay.ET);",
		See:     []string{"TRUNC"},
		Words:   "convert conversion cast type to real int time string",
	},

	// Operators as functions.
	op("ADD", "ADD(IN1, IN2, …)", "Adds numbers", "Adds two or more numbers, as + does: ADD(a, b, c) is a + b + c.", "total := ADD(a, b, c);", "plus sum add"),
	op("SUB", "SUB(IN1, IN2)", "Subtracts a number", "Subtracts IN2 from IN1, as - does.", "rest := SUB(total, used);", "minus subtract difference"),
	op("MUL", "MUL(IN1, IN2, …)", "Multiplies numbers", "Multiplies two or more numbers, as * does.", "area := MUL(width, height);", "times multiply product"),
	op("DIV", "DIV(IN1, IN2)", "Divides a number", "Divides IN1 by IN2, as / does. Integers divide without the remainder: DIV(7, 2) is 3.", "mean := DIV(total, count);", "divide quotient"),
	op("GT", "GT(IN1, IN2)", "Greater than", "TRUE where IN1 > IN2.", "tooHot := GT(temperature, 80);", "greater compare comparison"),
	op("GE", "GE(IN1, IN2)", "Greater than or equal", "TRUE where IN1 >= IN2.", "full := GE(count, 10);", "greater equal compare comparison"),
	op("EQ", "EQ(IN1, IN2)", "Equal", "TRUE where IN1 = IN2.", "atHome := EQ(position, 0);", "equal compare comparison same"),
	op("LE", "LE(IN1, IN2)", "Less than or equal", "TRUE where IN1 <= IN2.", "empty := LE(level, 0);", "less equal compare comparison"),
	op("LT", "LT(IN1, IN2)", "Less than", "TRUE where IN1 < IN2.", "low := LT(level, 20);", "less smaller compare comparison"),
	op("NE", "NE(IN1, IN2)", "Not equal", "TRUE where IN1 <> IN2.", "moved := NE(position, last);", "not equal different compare comparison"),
	{
		Name: "MOVE", Kind: "function", Group: gOps, Library: "Standard", Call: "MOVE(IN)",
		Summary: "Gives its input unchanged",
		Text:    "Gives IN unchanged: x := MOVE(y) is x := y.",
		Pins:    []Pin{in("IN", "any", "Any value."), result("MOVE", "any", "The same value.")},
		Example: "target := MOVE(source);",
		Words:   "copy assign move",
	},
}

func trig(name, summary, text, what, example, words string) Entry {
	unit, res := "REAL", "The result."
	if strings.HasPrefix(name, "A") {
		res = "The angle in radians."
	} else {
		what = "angle in radians"
	}
	return Entry{
		Name: name, Kind: "function", Group: gNumbers, Library: "Standard", Call: name + "(IN)",
		Summary: summary, Text: text,
		Pins:    []Pin{in("IN", "number", "The "+what+"."), result(name, unit, res)},
		Notes:   []string{"An angle in degrees is in radians times 180 / π: 90° is about 1.5708."},
		Example: example, Words: words,
	}
}

func bitShift(name, summary, text, example, words string) Entry {
	return Entry{
		Name: name, Kind: "function", Group: gBits, Library: "Standard", Call: name + "(IN, N)",
		Summary: summary, Text: text,
		Pins: []Pin{
			in("IN", "bits", "A BYTE, WORD, DWORD or LWORD, or an integer."),
			in("N", "integer", "By how many places."),
			result(name, "bits", "The bits shifted, of the type of IN."),
		},
		Example: example, See: []string{"SHL", "SHR", "ROL", "ROR"}, Words: words,
	}
}

func op(name, call, summary, text, example, words string) Entry {
	res, t := "The result.", "number"
	switch name {
	case "GT", "GE", "EQ", "LE", "LT", "NE":
		res, t = "TRUE or FALSE.", "BOOL"
	}
	pins := []Pin{in("IN1", "number", "The first value."), in("IN2", "number", "The second value.")}
	if strings.Contains(call, "…") {
		pins = []Pin{in("IN1, IN2, …", "number", "Two or more values.")}
	}
	return Entry{
		Name: name, Kind: "function", Group: gOps, Library: "Standard", Call: call,
		Summary: summary, Text: text, Pins: append(pins, result(name, t, res)),
		Notes:   []string{"The operator is shorter and reads better; the function is there for code written that way."},
		Example: example, Words: words,
	}
}
