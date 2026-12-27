(* Runs the dosing line on Start until no cup waits at the separator, every cup is out and
   no reject is on its way back, or until Stop, which lets the cups on the line finish first.

   The main chain only starts and stops the line. While it runs, each machine works on its
   own, in a small chain of its own:
     fillStep  lets one cup through the separator, fills it on the weighing belt and lets it
               go on;
     doseStep  pushes three tablets into the cup at the doser's stop, and counts those the
               light grid sees fall;
     magStep   keeps a lid ready on the pick plate of the lid magazine;
     lidStep   puts a lid onto the cup at the lid placer's stop;
     tipStep   takes each reject off the end of the return chute, turns it over the bin and
               sets it back onto the infeed belt, where it waits at the separator again.

   The cups cannot overtake each other on the main belt, so what is known about each one goes
   along with it in a ring of records, verdict[], in the order they left the filler. Each check
   along the belt keeps the number of the next cup to come to it, and adds what it finds:
     1 the weight is off, 16 the light grid did not count three tablets, 2 the level sensor
     did not see the juice, 4 the lid is missing or not white, and 8 for a cup that got a lid.
   The doser and the lid placer skip a cup that is already bad, so they save tablets and lids.
   As a cup comes to the reject gate, the gate swings in for a bad one, so that it goes off
   onto the reject lane and rolls back down the chute, and back for a good one, which is taken
   off at the end of the belt. A doser whose tube is empty waits for tablets before it starts
   on a cup; one that runs out part way leaves the cup short, and it goes round again.
   While a machine waits, the cups queue up before its stop. The ring tells how many are on
   their way to it, so the filler and the doser let a cup go only where there is room for it:
   a cup that could not get clear of their stop would have the stop close onto it.

   B20, the load cell, is 0 to 27648 for 0 to 500 g. *)
PROGRAM PLC_PRG
VAR CONSTANT
	TARGET : REAL := 200.0;       (* g of juice in each cup *)
	TOLERANCE : REAL := 2.0;      (* g it may be off *)
	FINE_FROM : REAL := 12.0;     (* g before the target at which the small valve takes over *)
	PER_CUP : INT := 3;           (* tablets in each cup *)
	RING : INT := 16;
	DOSER_ROOM : INT := 2;        (* cups that fit before the doser's stop, the one at it too *)
	LID_ROOM : INT := 4;          (* cups that fit between the doser and the lid placer's stop *)
	STOPWATCH : TIME := T#1h;     (* longer than any step takes: these timers only count *)
END_VAR
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	nextStep : INT;         (* the step it goes to next *)
	stepDelay : TIME;       (* how long it waits before it goes there *)
	stepTimer : TON;

	running : BOOL;               (* started and not yet stopped *)
	stopping : BOOL;              (* Stop was pressed: finish the cups on the line, then wait for Start *)
	base : BOOL;                  (* every unit at rest *)
	idle : TON;                   (* nothing to do for a while: the line stops *)
	waited : TON;                 (* a cup has stood at the separator for a moment *)

	verdict : ARRAY[0..15] OF INT;
	nextIn : INT;                 (* the number the next cup from the filler gets *)
	atDoser, atLevel, atLid, atColour, atGate : INT;   (* the next cup to come to each *)
	returning : INT;              (* rejects on their way back to the tipper *)

	fillStep, doseStep, magStep, lidStep, tipStep : INT;
	fillLast, doseLast, lidLast, tipLast : INT;
	fillTimer, doseTimer, lidTimer, tipTimer : TON;   (* how long each chain has been in its step *)

	grams : REAL;                 (* on the load cell *)
	tare : REAL;                  (* the empty cup *)
	net : REAL;                   (* juice in the cup *)

	strokes : INT;                (* tablets the doser pushed out for this cup *)
	counted : INT;                (* tablets the light grid saw fall *)
	levelSeen, white, other : BOOL;
	tabletEdge, gateEdge : R_TRIG;
	levelEdge, colourEdge : F_TRIG;
END_VAR

(* Off unless a step needs them. *)
lStart := FALSE;
lReset := NOT powerOk;
lGreen := running;
lAmber := lidsEmpty OR tabletsEmpty OR NOT powerOk;
(* The infeed belt runs whenever there is power, so the cups put onto it queue up at the
   separator. *)
infeedRun := powerOk;
mainRun := running OR stopping;
IF NOT stop AND running THEN
	stopping := TRUE;
	running := FALSE;
END_IF

grams := INT_TO_REAL(B20) * 500.0 / 27648.0;
base := nozzleUp AND NOT nozzleIn AND lidUp AND armAtMag AND NOT lidHolding AND lidPushBack AND doserBack
	AND gateIsOut AND tipperUp AND upright AND NOT tipperHolding;

(* Without power, start again from the beginning. *)
IF NOT powerOk THEN
	currentStep := 0;
	nextStep := 0;
END_IF

CASE currentStep OF
	0: (* Init: nothing known about the cups on the line *)
		running := FALSE;
		stopping := FALSE;
		separate := FALSE;
		weighRun := FALSE;
		fillRelease := FALSE;
		nozzleDown := FALSE;
		coarse := FALSE;
		fine := FALSE;
		dose := FALSE;
		doserRelease := FALSE;
		armToBelt := FALSE;
		armToMag := TRUE;
		lidDown := FALSE;
		lidVacuum := FALSE;
		lidPush := FALSE;
		lidRelease := FALSE;
		gateIn := FALSE;
		tipperGo := FALSE;
		tipperDown := FALSE;
		tipperGrip := FALSE;
		tipperTurn := FALSE;
		nextIn := 0;
		atDoser := 0;
		atLevel := 0;
		atLid := 0;
		atColour := 0;
		atGate := 0;
		returning := 0;
		fillStep := 0;
		doseStep := 0;
		magStep := 0;
		lidStep := 0;
		tipStep := 0;
		nextStep := 10;
		stepDelay := T#0ms;

	10: (* Ready: the start lamp asks for Start *)
		running := FALSE;
		stopping := FALSE;
		lStart := base AND powerOk;
		IF start AND base AND powerOk THEN
			running := TRUE;
			nextStep := 20;
			stepDelay := T#0ms;
		END_IF

	20: (* The line runs. Once nothing waits at the separator, or after Stop, every cup is out
	       and no reject is on its way back, it stops. *)
		idle(IN := (stopping OR NOT cupWaiting) AND fillStep = 0 AND doseStep = 0 AND lidStep = 0 AND tipStep = 0
			AND atGate = nextIn AND returning = 0 AND NOT cupAtFiller AND NOT cupAtDoser AND NOT cupAtLid AND NOT rejectWaiting, PT := T#8s);
		IF idle.Q THEN
			running := FALSE;
			stopping := FALSE;
			gateIn := FALSE;
			idle(IN := FALSE);
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF
END_CASE

(* The filler: one cup at a time through the separator, onto the weighing belt and to its
   stop, filled there by weight and let go. *)
fillTimer(IN := fillStep = fillLast, PT := STOPWATCH);
fillLast := fillStep;
weighRun := (running OR stopping) AND (fillStep < 30 OR fillStep = 70);
waited(IN := cupWaiting, PT := T#1s);
CASE fillStep OF
	0: (* Wait for a cup at the separator. One that comes back from the tipper on its own
	      must first have come up against the front finger, or the rear one would hit it. *)
		IF running AND waited.Q AND NOT cupAtFiller AND nozzleUp THEN
			fillStep := 10;
		END_IF

	10: (* Let it go, and hold the next one *)
		separate := TRUE;
		IF NOT cupWaiting THEN
			fillStep := 15;
		END_IF

	15: (* Close the front finger once the cup is well past it: the sensor loses the cup when
	       its foot is still over the finger. *)
		IF fillTimer.ET > T#700ms THEN
			separate := FALSE;
			fillStep := 20;
		END_IF

	20: (* Wait until it stands at the stop and the load cell is steady *)
		IF NOT cupAtFiller THEN
			fillTimer(IN := FALSE);
		ELSIF fillTimer.ET > T#500ms THEN
			tare := grams;
			fillStep := 30;
		END_IF

	30: (* Nozzle down into the cup *)
		nozzleDown := TRUE;
		IF nozzleIn THEN
			coarse := TRUE;
			fillStep := 40;
		END_IF

	40: (* Fast, until nearly full *)
		net := grams - tare;
		IF net >= TARGET - FINE_FROM OR fillTimer.ET > T#15s THEN
			coarse := FALSE;
			fine := TRUE;
			fillStep := 50;
		END_IF

	50: (* Slowly, the last grams *)
		net := grams - tare;
		IF net >= TARGET OR fillTimer.ET > T#10s THEN
			fine := FALSE;
			nozzleDown := FALSE;
			fillStep := 60;
		END_IF

	60: (* Nozzle up, and weigh what went in *)
		IF nozzleUp AND fillTimer.ET > T#300ms THEN
			net := grams - tare;
			verdict[nextIn] := SEL(ABS(net - TARGET) > TOLERANCE, 0, 1);
			nextIn := (nextIn + 1) MOD RING;
			fillStep := 70;
		END_IF

	70: (* Let the cup go on to the main belt, once there is room for it before the doser *)
		IF (nextIn - atDoser + RING) MOD RING <= DOSER_ROOM THEN
			fillRelease := TRUE;
		END_IF
		IF cupAtFiller THEN
			fillTimer(IN := FALSE);
		ELSIF fillTimer.ET > T#800ms THEN
			fillRelease := FALSE;
			fillStep := 0;
		END_IF
END_CASE

(* The doser: three tablets into each good cup at its stop, one stroke of the slider each.
   The light grid gives a short pulse for each tablet that falls through it, and the cup is
   bad unless it counted three. *)
tabletEdge(CLK := tablet);
IF tabletEdge.Q THEN
	counted := counted + 1;
END_IF
doseTimer(IN := doseStep = doseLast, PT := STOPWATCH);
doseLast := doseStep;
CASE doseStep OF
	0: (* A cup at the stop, once it has left the filler *)
		IF cupAtDoser AND atDoser <> nextIn THEN
			IF verdict[atDoser] <> 0 THEN
				doseStep := 50;
			ELSIF NOT tabletsEmpty AND doserBack THEN
				strokes := 0;
				counted := 0;
				doseStep := 10;
			END_IF
		END_IF

	10: (* Push one out, unless the tube has run empty *)
		IF tabletsEmpty THEN
			doseStep := 40;
		ELSIF doserBack THEN
			dose := TRUE;
			doseStep := 20;
		END_IF

	20: (* Until the tablet is out *)
		IF doserOut THEN
			dose := FALSE;
			strokes := strokes + 1;
			doseStep := 30;
		END_IF

	30: (* Back, for the next one *)
		IF doserBack THEN
			IF strokes >= PER_CUP THEN
				doseStep := 40;
			ELSE
				doseStep := 10;
			END_IF
		END_IF

	40: (* Let the last one fall through the grid, then count *)
		IF doseTimer.ET > T#300ms THEN
			IF counted <> PER_CUP THEN
				verdict[atDoser] := verdict[atDoser] + 16;
			END_IF
			doseStep := 50;
		END_IF

	50: (* Let the cup go on, once there is room for it before the lid placer *)
		IF (atDoser - atLid + RING) MOD RING < LID_ROOM THEN
			doserRelease := TRUE;
		END_IF
		IF cupAtDoser THEN
			doseTimer(IN := FALSE);
		ELSIF doseTimer.ET > T#600ms THEN
			doserRelease := FALSE;
			atDoser := (atDoser + 1) MOD RING;
			doseStep := 0;
		END_IF
END_CASE

(* The level sensor: as a cup has gone by, whether it saw the juice through the wall. *)
IF cupAtLevel AND NOT levelSeen THEN
	levelSeen := levelOk;
END_IF
levelEdge(CLK := cupAtLevel);
IF levelEdge.Q THEN
	IF NOT levelSeen THEN
		verdict[atLevel] := verdict[atLevel] + 2;
	END_IF
	levelSeen := FALSE;
	atLevel := (atLevel + 1) MOD RING;
END_IF

(* The lid magazine: a lid ready on the pick plate whenever there is none and the arm is not
   taking one. *)
CASE magStep OF
	0: (* Wait until the pick plate is free *)
		IF (running OR stopping) AND NOT lidReady AND NOT lidsEmpty AND lidPushBack AND lidUp THEN
			magStep := 10;
		END_IF
	10: (* Push a lid out *)
		lidPush := TRUE;
		IF lidPushOut THEN
			lidPush := FALSE;
			magStep := 20;
		END_IF
	20: (* The pusher back *)
		IF lidPushBack THEN
			magStep := 0;
		END_IF
END_CASE

(* The lid placer: a lid onto each good cup at its stop. *)
lidTimer(IN := lidStep = lidLast, PT := STOPWATCH);
lidLast := lidStep;
CASE lidStep OF
	0: (* A cup at the stop, once the level sensor has had its say *)
		IF cupAtLid AND atLid <> atLevel THEN
			IF verdict[atLid] <> 0 THEN
				lidStep := 70;
			ELSIF lidReady AND armAtMag AND lidUp AND lidPushBack THEN
				lidStep := 10;
			END_IF
		END_IF

	10: (* Take the lid *)
		lidDown := TRUE;
		lidVacuum := TRUE;
		IF lidHolding THEN
			lidDown := FALSE;
			lidStep := 20;
		END_IF

	20: (* Lift it and swing over the cup *)
		IF lidUp THEN
			armToMag := FALSE;
			armToBelt := TRUE;
		END_IF
		IF armAtBelt THEN
			armToBelt := FALSE;
			lidStep := 30;
		END_IF

	30: (* Down onto the cup, and let go *)
		lidDown := TRUE;
		IF lidTimer.ET > T#600ms THEN
			lidVacuum := FALSE;
		END_IF
		IF lidTimer.ET > T#800ms THEN
			lidDown := FALSE;
			verdict[atLid] := verdict[atLid] + 8;
			lidStep := 40;
		END_IF

	40: (* Up, and back over the magazine *)
		IF lidUp THEN
			armToMag := TRUE;
			lidStep := 70;
		END_IF

	70: (* Let the cup go on *)
		lidRelease := TRUE;
		IF cupAtLid THEN
			lidTimer(IN := FALSE);
		ELSIF lidTimer.ET > T#600ms THEN
			lidRelease := FALSE;
			atLid := (atLid + 1) MOD RING;
			lidStep := 0;
		END_IF
END_CASE

(* The colour sensor: as a cup has gone by, whether it saw a white lid and nothing else. *)
IF cupAtColour THEN
	white := white OR lidWhite;
	other := other OR lidRed OR lidBlue;
END_IF
colourEdge(CLK := cupAtColour);
IF colourEdge.Q THEN
	IF verdict[atColour] = 8 AND (NOT white OR other) THEN
		verdict[atColour] := verdict[atColour] + 4;
	END_IF
	white := FALSE;
	other := FALSE;
	atColour := (atColour + 1) MOD RING;
END_IF

(* The reject gate: as a cup comes to it, in for a bad cup and back for a good one. A bad
   cup is on its way back to the tipper until the tipper takes it. *)
gateEdge(CLK := cupAtGate);
IF gateEdge.Q AND atGate <> atColour THEN
	gateIn := verdict[atGate] <> 8;
	IF gateIn THEN
		returning := returning + 1;
	END_IF
	atGate := (atGate + 1) MOD RING;
END_IF

(* The cup tipper: a reject off the end of the chute, emptied over the bin and set back onto
   the infeed belt once its start is free. The carriage goes to place 0, the chute, 1, the
   bin, or 2, the belt, as go comes on, and says when it is there. *)
tipTimer(IN := tipStep = tipLast, PT := STOPWATCH);
tipLast := tipStep;
CASE tipStep OF
	0: (* A reject waits at the end of the chute *)
		IF (running OR stopping) AND rejectWaiting AND tipperUp AND upright AND NOT tipperHolding THEN
			tipperRec0 := FALSE;
			tipperRec1 := FALSE;
			tipStep := 10;
		END_IF

	10, 50, 80, 130: (* Go to the place set, and on to the next step once there *)
		tipperGo := TRUE;
		IF tipTimer.ET > T#100ms AND tipperAt THEN
			tipperGo := FALSE;
			tipStep := tipStep + 10;
		END_IF

	20: (* Down, and close the gripper on the cup *)
		tipperDown := TRUE;
		IF tipperLowered THEN
			tipperGrip := TRUE;
			tipStep := 30;
		END_IF

	30: (* Lift it once it holds *)
		IF tipperHolding THEN
			tipperDown := FALSE;
			returning := MAX(returning - 1, 0);
			tipStep := 40;
		END_IF

	40: (* Up, then over the bin *)
		IF tipperUp THEN
			tipperRec0 := TRUE;
			tipperRec1 := FALSE;
			tipStep := 50;
		END_IF

	60: (* Turn it over, and let it drain *)
		tipperTurn := TRUE;
		IF tipped AND tipTimer.ET > T#1s THEN
			tipperTurn := FALSE;
			tipStep := 70;
		END_IF

	70: (* Turned back, then over the belt *)
		IF upright THEN
			tipperRec0 := FALSE;
			tipperRec1 := TRUE;
			tipStep := 80;
		END_IF

	90: (* Down onto the belt once its start is free, and let go *)
		IF infeedFree OR tipperDown THEN
			tipperDown := TRUE;
			IF tipTimer.ET > T#800ms THEN
				tipperGrip := FALSE;
				tipStep := 100;
			END_IF
		ELSE
			tipTimer(IN := FALSE);
		END_IF

	100: (* Up, and back over the chute *)
		IF tipTimer.ET > T#300ms THEN
			tipperDown := FALSE;
		END_IF
		IF NOT tipperDown AND tipperUp THEN
			tipperRec0 := FALSE;
			tipperRec1 := FALSE;
			tipStep := 130;
		END_IF

	140: (* Done: wait for the next reject *)
		tipStep := 0;
END_CASE

(* The chain moves on: once nextStep differs from currentStep, it waits stepDelay, and then
   goes there. *)
stepTimer(IN := currentStep <> nextStep, PT := stepDelay);
IF stepTimer.Q THEN
	currentStep := nextStep;
	stepTimer(IN := FALSE);
END_IF
END_PROGRAM
