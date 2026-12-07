(* Runs the filling line on Start until no cup waits at the separator and every cup is out,
   or until Stop, which lets the cups on the line finish first.

   The main chain only starts and stops the line. While it runs, each machine works on its
   own, in a small chain of its own:
     fillStep  lets one cup through the separator, fills it on the weighing belt and lets it
               go on;
     magStep   keeps a lid ready on the pick plate of the lid magazine;
     lidStep   puts a lid onto the cup at the lid placer's stop;
     pressStep presses the lid on at the press's stop, sets the reject gate and lets the cup go.

   The cups cannot overtake each other on the main belt, so what is known about each one goes
   along with it in a ring of records, verdict[], in the order they left the filler. Each check
   along the belt keeps the number of the next cup to come to it, and adds what it finds:
     1 the weight is off, 2 the level sensor did not see the juice, 4 the lid is missing or
     not white, and 8 for a cup that got a lid.
   The lid placer skips a cup that is already bad, so it saves a lid, and the press skips a cup
   without a lid. At the press the gate is swung in for a bad cup, so that it goes off onto the
   reject lane, and back for a good one, which is taken off at the end of the belt.

   B16, the load cell, is 0 to 27648 for 0 to 500 g. *)
PROGRAM StepChain
VAR CONSTANT
	TARGET : REAL := 200.0;       (* g of juice in each cup *)
	TOLERANCE : REAL := 2.0;      (* g it may be off *)
	FINE_FROM : REAL := 12.0;     (* g before the target at which the small valve takes over *)
	RING : INT := 16;
END_VAR
VAR
	running : BOOL;               (* started and not yet stopped *)
	stopping : BOOL;              (* Stop was pressed: finish the cups on the line, then wait for Start *)
	base : BOOL;                  (* every unit at rest *)
	idle : TON;                   (* nothing to do for a while: the line stops *)

	verdict : ARRAY [0..15] OF INT;
	nextIn : INT;                 (* the number the next cup from the filler gets *)
	atLevel, atLid, atColour, atPress : INT;   (* the next cup to come to each *)

	fillStep, magStep, lidStep, pressStep : INT;
	fillLast, lidLast, pressLast : INT;
	fillTimer, lidTimer, pressTimer : TON;   (* how long each chain has been in its step *)

	grams : REAL;                 (* on the load cell *)
	tare : REAL;                  (* the empty cup *)
	net : REAL;                   (* juice in the cup *)

	levelSeen, white, other : BOOL;
	levelEdge, colourEdge : F_TRIG;
END_VAR

(* Off unless a step needs them. *)
lStart := FALSE;
lReset := NOT powerOk;
lGreen := running;
lAmber := lidsEmpty OR NOT powerOk;
(* The infeed belt runs whenever there is power, so the cups put onto it queue up at the
   separator. *)
infeedRun := powerOk;
mainRun := running OR stopping;
IF NOT stop AND running THEN
	stopping := TRUE;
	running := FALSE;
END_IF

grams := INT_TO_REAL(B16) * 500.0 / 27648.0;
base := nozzleUp AND NOT nozzleIn AND lidUp AND armAtMag AND NOT lidHolding AND lidPushBack AND pressTop AND gateIsOut;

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
		armToBelt := FALSE;
		armToMag := TRUE;
		lidDown := FALSE;
		lidVacuum := FALSE;
		lidPush := FALSE;
		lidRelease := FALSE;
		pressDown := FALSE;
		pressRelease := FALSE;
		gateIn := FALSE;
		nextIn := 0;
		atLevel := 0;
		atLid := 0;
		atColour := 0;
		atPress := 0;
		fillStep := 0;
		magStep := 0;
		lidStep := 0;
		pressStep := 0;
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

	20: (* The line runs. Once nothing waits at the separator, or after Stop, and every cup is
	       out, it stops. *)
		idle(IN := (stopping OR NOT cupWaiting) AND fillStep = 0 AND lidStep = 0 AND pressStep = 0
			AND atPress = nextIn AND NOT cupAtFiller AND NOT cupAtLid AND NOT cupAtPress, PT := T#5s);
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
fillTimer(IN := fillStep = fillLast, PT := T#1h);
fillLast := fillStep;
weighRun := (running OR stopping) AND (fillStep < 30 OR fillStep = 70);
CASE fillStep OF
	0: (* Wait for a cup at the separator *)
		IF running AND cupWaiting AND NOT cupAtFiller AND nozzleUp THEN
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

	70: (* Let the cup go on to the main belt *)
		fillRelease := TRUE;
		IF cupAtFiller THEN
			fillTimer(IN := FALSE);
		ELSIF fillTimer.ET > T#800ms THEN
			fillRelease := FALSE;
			fillStep := 0;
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
	0:
		IF (running OR stopping) AND NOT lidReady AND NOT lidsEmpty AND lidPushBack AND lidUp THEN
			magStep := 10;
		END_IF
	10:
		lidPush := TRUE;
		IF lidPushOut THEN
			lidPush := FALSE;
			magStep := 20;
		END_IF
	20:
		IF lidPushBack THEN
			magStep := 0;
		END_IF
END_CASE

(* The lid placer: a lid onto each good cup at its stop. *)
lidTimer(IN := lidStep = lidLast, PT := T#1h);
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

(* The press: snaps the lid on, sets the gate for the cup and lets it go. *)
pressTimer(IN := pressStep = pressLast, PT := T#1h);
pressLast := pressStep;
CASE pressStep OF
	0: (* A cup at the stop, once the colour sensor has had its say *)
		IF cupAtPress AND atPress <> atColour THEN
			IF verdict[atPress] = 8 THEN
				pressStep := 10;
			ELSE
				pressStep := 30;
			END_IF
		END_IF

	10: (* Press until the pressure switch has been on for the lid to snap on *)
		pressDown := TRUE;
		IF NOT pressForce THEN
			pressTimer(IN := FALSE);
		ELSIF pressTimer.ET > T#400ms THEN
			pressDown := FALSE;
			pressStep := 20;
		END_IF

	20:
		IF pressTop THEN
			pressStep := 30;
		END_IF

	30: (* The gate in for a bad cup, back for a good one *)
		gateIn := verdict[atPress] <> 8;
		IF (gateIn AND gateIsIn) OR (NOT gateIn AND gateIsOut) THEN
			pressStep := 40;
		END_IF

	40: (* Let the cup go *)
		pressRelease := TRUE;
		IF cupAtPress THEN
			pressTimer(IN := FALSE);
		ELSIF pressTimer.ET > T#600ms THEN
			pressRelease := FALSE;
			atPress := (atPress + 1) MOD RING;
			pressStep := 0;
		END_IF
END_CASE
END_PROGRAM
