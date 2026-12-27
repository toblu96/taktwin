(* Runs the assembly cell on Start until the housing magazine is empty and every part is out,
   or until Stop, which ends the cycle first.

   The main chain turns the dial: it locks it with the bolt, lets every station work on the
   nest in front of it, unlocks it and turns it on by one nest, 45°. It counts the encoder's
   steps on the way, 15 to a nest, switches to creep speed three before the end and stops
   once the index sensor sees the next flag.

   What is in each nest goes round with the dial in part[], by the station the nest stands at:
     0 empty, 1 housing, 2 marked, 3 bushing inserted, 4 pressed, 5 good, 6 bad,
     9 something the check before station 1 found in a nest that should be empty.
   Only a good part is set onto a carrier, whose tag gets 1; anything else is pushed out at
   the reject station.

   The analogue inputs are 0 to 27648 for 0 to 10 V:
     B17, the press's travel: the ram meets a bushing that stands proud at about 3.2 V
       (8765) and follows it down until it is home, at about 6.6 V (18200); on a housing
       without one it goes on to 7.5 V (20736). A bushing that sticks in a burred bore, or
       one with a high collar, stops it 5 to 6 mm higher, at about 5.6 V (15400 to 15900).
       Only from 6.4 V to 7.1 V (17700 to 19584) is the bushing home.
     B18, the inspection laser, 20 to 120 mm: 55 mm to the flange of a bushing that sits
       right (9677), about 50 mm to one that sticks or has a high collar (8300), and 60 mm
       to the rim of a housing without one (11059). Only 53 to 57 mm (9124 to 10230) is
       right. *)
PROGRAM PLC_PRG
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	nextStep : INT;         (* the step it goes to next *)
	stepDelay : TIME;       (* how long it waits before it goes there *)
	stepTimer : TON;

	part : ARRAY[1..8] OF INT;   (* what is in the nest at each station *)
	i : INT;
	last : INT;                   (* the nest that comes round from station 8 *)
	running : BOOL;               (* started and not yet stopped *)
	stopping : BOOL;              (* Stop was pressed: end the cycle, then wait for Start *)
	base : BOOL;                  (* every unit at rest *)

	(* Each station's job in the cycle: 0 none, 1 working, 2 done. *)
	jobLoad, jobMark, jobInsert, jobPress, jobInspect, jobEject, jobUnload : INT;
	load, insert, unload : PickPlace;
	pressStep, ejectStep, unloadStep, magStep : INT;
	pressTimer, pressLimit, markTimer, markLimit, loadWait, inspectTimer, bushingTimer, releaseTimer : TON;

	count : INT;                  (* encoder steps since the dial set off *)
	encEdge : R_TRIG;
	inPosEdge : R_TRIG;
END_VAR

(* Off unless a step needs them. *)
dialCw := FALSE;
dialCcw := FALSE;
lStart := FALSE;
lReset := NOT powerOk;
lGreen := running;
lAmber := magEmpty OR NOT powerOk;
feederRun := running;
(* The carriers come and go on their own line, which runs whenever there is power. Its belt
   stops while a carrier waits at the stop, so the carriers behind keep their gaps. *)
convRun := powerOk AND (NOT carrierAtStop OR unloadStep = 30);
IF NOT stop THEN
	stopping := TRUE;
END_IF

base := loadUp AND loadAtOuter AND NOT loadHolding AND loadTurnedBack AND insUp AND insAtOuter AND NOT insHolding
	AND unlUp AND unlAtOuter AND NOT unlHolding AND pressTop AND ejectBack AND magBack
	AND boltFree AND dialInPos;

(* The edges of the encoder and the index sensor, before the chain looks at them. *)
encEdge(CLK := encA);
inPosEdge(CLK := dialInPos);

(* Without power, start again from the beginning. *)
IF NOT powerOk THEN
	currentStep := 0;
	nextStep := 0;
END_IF

CASE currentStep OF
	0: (* Init: nothing known about the nests *)
		running := FALSE;
		stopping := FALSE;
		boltLock := FALSE;
		dialCreep := FALSE;
		markStart := FALSE;
		pressDown := FALSE;
		pressUp := FALSE;
		eject := FALSE;
		magPush := FALSE;
		stopRelease := FALSE;
		rfidWrite := FALSE;
		FOR i := 1 TO 8 DO
			part[i] := 0;
		END_FOR
		jobLoad := 0;
		jobMark := 0;
		jobInsert := 0;
		jobPress := 0;
		jobInspect := 0;
		jobEject := 0;
		jobUnload := 0;
		pressStep := 0;
		ejectStep := 0;
		unloadStep := 0;
		magStep := 0;
		nextStep := 10;
		stepDelay := T#0ms;

	10: (* Ready: the start lamp asks for Start *)
		running := FALSE;
		lStart := base AND powerOk;
		IF start AND base AND powerOk THEN
			running := TRUE;
			stopping := FALSE;
			nextStep := 20;
			stepDelay := T#0ms;
		END_IF

	20: (* Lock the dial *)
		boltLock := TRUE;
		IF boltLocked THEN
			nextStep := 30;
			stepDelay := T#0ms;
		END_IF

	30: (* Each station works on the nest in front of it *)
		IF jobLoad = 0 THEN
			jobLoad := SEL(part[1] = 0 AND (magAtPick OR NOT magEmpty), 2, 1);
		END_IF
		IF jobMark = 0 THEN
			jobMark := SEL(part[2] = 1, 2, 1);
		END_IF
		IF jobInsert = 0 THEN
			jobInsert := SEL(part[3] = 2, 2, 1);
		END_IF
		IF jobPress = 0 THEN
			jobPress := SEL(part[4] = 3, 2, 1);
		END_IF
		IF jobInspect = 0 THEN
			jobInspect := SEL(part[5] = 4, 2, 1);
		END_IF
		IF jobEject = 0 THEN
			jobEject := SEL(part[6] <> 0 AND part[6] <> 5, 2, 1);
		END_IF
		IF jobUnload = 0 THEN
			jobUnload := SEL(part[7] = 5, 2, 1);
		END_IF
		(* The check before station 1: a nest there should be empty. *)
		IF nestOccupied AND part[8] = 0 THEN
			part[8] := 9;
		END_IF
		IF jobLoad = 2 AND jobMark = 2 AND jobInsert = 2 AND jobPress = 2 AND jobInspect = 2 AND jobEject = 2 AND jobUnload = 2 THEN
			jobLoad := 0;
			jobMark := 0;
			jobInsert := 0;
			jobPress := 0;
			jobInspect := 0;
			jobEject := 0;
			jobUnload := 0;
			nextStep := 40;
			stepDelay := T#0ms;
		END_IF

	40: (* Unlock the dial *)
		boltLock := FALSE;
		IF boltFree THEN
			nextStep := 50;
			stepDelay := T#0ms;
		END_IF

	50: (* Go on, or stop once Stop was pressed or everything is out *)
		IF stopping OR (magEmpty AND NOT magAtPick AND part[1] = 0 AND part[2] = 0 AND part[3] = 0 AND part[4] = 0
				AND part[5] = 0 AND part[6] = 0 AND part[7] = 0 AND part[8] = 0) THEN
			nextStep := 10;
		ELSE
			count := 0;
			nextStep := 60;
		END_IF
		stepDelay := T#0ms;

	60: (* Turn the dial on by one nest. Once it is there, each nest is at the next station.
	       The chain stays in this step for the moment it waits before the next one, so the
	       motor runs only until then. *)
		IF nextStep = 60 THEN
			dialCw := TRUE;
			IF encEdge.Q THEN
				count := count + 1;
			END_IF
			dialCreep := count >= 12;
			IF inPosEdge.Q AND count >= 12 THEN
				dialCw := FALSE;
				dialCreep := FALSE;
				last := part[8];
				FOR i := 8 TO 2 BY -1 DO
					part[i] := part[i - 1];
				END_FOR
				part[1] := last;
				nextStep := 20;
				stepDelay := T#100ms;
			END_IF
		END_IF
END_CASE

(* Station 1: a housing out of the magazine into the nest, turned over on the way if it lies
   upside down at the magazine. It starts once one waits there. With the magazine empty and
   none on its way, the nest goes on empty after a moment, and the cell takes the next housing
   once the magazine is filled again. *)
loadWait(IN := jobLoad = 1 AND NOT load.busy AND NOT magAtPick AND magEmpty AND magStep = 0, PT := T#1s);
IF loadWait.Q THEN
	jobLoad := 2;
END_IF
load(start := jobLoad = 1 AND (magAtPick AND magBack OR load.busy), intoNest := TRUE, canPick := magAtPick AND magBack, canPlace := TRUE,
	atDial := loadAtDial, atOuter := loadAtOuter, up := loadUp, holding := loadHolding,
	turnOver := NOT magUpright, turned := loadTurned, turnedBack := loadTurnedBack, reset := NOT powerOk);
loadToDial := load.toDial;
loadToOuter := load.toOuter;
loadDown := load.down;
loadGrip := load.hold;
loadTurn := load.turn;
IF jobLoad = 1 AND load.done THEN
	IF NOT load.fault THEN
		part[1] := 1;
	END_IF
	jobLoad := 2;
END_IF

(* The magazine pushes the next housing out whenever none waits and the gripper is up. *)
CASE magStep OF
	0: (* Wait until the pick place is free *)
		IF running AND NOT magAtPick AND NOT magEmpty AND loadUp THEN
			magStep := 1;
		END_IF
	1: (* Push a housing out *)
		magPush := TRUE;
		IF magOut THEN
			magPush := FALSE;
			magStep := 2;
		END_IF
	2: (* The pusher back *)
		IF magBack THEN
			magStep := 0;
		END_IF
END_CASE

(* Station 2: mark the code round the rim. *)
IF jobMark = 1 THEN
	markStart := markPresent;
	markTimer(IN := NOT markPresent, PT := T#500ms);
	markLimit(IN := markPresent, PT := T#8s);
	IF markDone THEN
		markStart := FALSE;
		part[2] := 2;
		jobMark := 2;
	ELSIF markTimer.Q THEN
		part[2] := 0;
		jobMark := 2;
	ELSIF markLimit.Q THEN
		(* The laser did not say it was done: the part goes on unmarked, as a reject. *)
		markStart := FALSE;
		part[2] := 6;
		jobMark := 2;
	END_IF
ELSE
	markStart := FALSE;
	markTimer(IN := FALSE);
	markLimit(IN := FALSE);
END_IF

(* Station 3: a bushing from the feeder into the housing. Without one within 5 s the part
   goes on without, and is a reject. *)
bushingTimer(IN := jobInsert = 1 AND NOT insert.busy AND NOT bushingReady, PT := T#5s);
insert(start := jobInsert = 1 AND (bushingReady OR insert.busy), intoNest := TRUE, canPick := bushingReady, canPlace := TRUE,
	atDial := insAtDial, atOuter := insAtOuter, up := insUp, holding := insHolding, reset := NOT powerOk);
insToDial := insert.toDial;
insToOuter := insert.toOuter;
insDown := insert.down;
insVacuum := insert.hold;
IF jobInsert = 1 AND insert.done THEN
	IF NOT insert.fault THEN
		part[3] := 3;
	END_IF
	jobInsert := 2;
ELSIF jobInsert = 1 AND bushingTimer.Q THEN
	jobInsert := 2;
END_IF

(* Station 4: press the bushing home, and judge how far the ram came down. *)
CASE pressStep OF
	0: (* Wait for a part to press *)
		pressDown := FALSE;
		pressUp := FALSE;
		IF jobPress = 1 THEN
			pressStep := 10;
		END_IF
	10: (* Down until the ram has pushed the bushing home, and hold it there for a moment. It
	       judges by how far the ram came down: short of home within 2 s, the bushing still
	       stands proud, and past it, there is none. *)
		pressDown := TRUE;
		pressTimer(IN := pressForce AND B17 >= 17700, PT := T#200ms);
		pressLimit(IN := TRUE, PT := T#2s);
		IF pressTimer.Q OR pressLimit.Q THEN
			IF pressTimer.Q AND B17 <= 19584 THEN
				part[4] := 4;
			ELSE
				part[4] := 6;
			END_IF
			pressTimer(IN := FALSE);
			pressLimit(IN := FALSE);
			pressStep := 20;
		END_IF
	20: (* Up again *)
		pressDown := FALSE;
		pressUp := TRUE;
		IF pressTop THEN
			pressUp := FALSE;
			jobPress := 2;
			pressStep := 0;
		END_IF
END_CASE

(* Station 5: the height of the bushing and the code. *)
inspectTimer(IN := jobInspect = 1, PT := T#300ms);
IF jobInspect = 1 AND inspectTimer.Q THEN
	IF codeOk AND B18 >= 9124 AND B18 <= 10230 THEN
		part[5] := 5;
	ELSE
		part[5] := 6;
	END_IF
	jobInspect := 2;
END_IF

(* Station 6: push out whatever is not good. *)
CASE ejectStep OF
	0: (* Wait for a part to push out *)
		eject := FALSE;
		IF jobEject = 1 THEN
			ejectStep := 10;
		END_IF
	10: (* Push it out *)
		eject := TRUE;
		IF ejectOut THEN
			eject := FALSE;
			ejectStep := 20;
		END_IF
	20: (* The pusher back *)
		IF ejectBack THEN
			part[6] := 0;
			jobEject := 2;
			ejectStep := 0;
		END_IF
END_CASE

(* Station 7: a good part onto the carrier at the stop, 1 into its tag, and the carrier on. *)
unload(start := unloadStep = 10, intoNest := FALSE, canPick := TRUE, canPlace := carrierAtStop,
	atDial := unlAtDial, atOuter := unlAtOuter, up := unlUp, holding := unlHolding, reset := NOT powerOk);
unlToDial := unload.toDial;
unlToOuter := unload.toOuter;
unlDown := unload.down;
unlVacuum := unload.hold;
CASE unloadStep OF
	0: (* Wait for a part to take off *)
		IF jobUnload = 1 THEN
			unloadStep := 10;
		END_IF
	10: (* The part onto the carrier *)
		IF unload.done THEN
			part[7] := 0;
			unloadStep := SEL(unload.fault, 20, 40);
		END_IF
	20: (* Write 1 into word 0 of the tag *)
		rfidA0 := FALSE;
		rfidA1 := FALSE;
		rfidD0 := TRUE;
		rfidD1 := FALSE;
		rfidD2 := FALSE;
		rfidD3 := FALSE;
		rfidWrite := TRUE;
		IF rfidDone OR rfidFault THEN
			rfidWrite := FALSE;
			unloadStep := 30;
		END_IF
	30: (* Lower the stop until the carrier has gone past it *)
		stopRelease := TRUE;
		releaseTimer(IN := NOT carrierAtStop, PT := T#700ms);
		IF releaseTimer.Q THEN
			stopRelease := FALSE;
			releaseTimer(IN := FALSE);
			unloadStep := 40;
		END_IF
	40: (* Done: wait for the next part *)
		jobUnload := 2;
		unloadStep := 0;
END_CASE

(* The chain moves on: once nextStep differs from currentStep, it waits stepDelay, and then
   goes there. *)
stepTimer(IN := currentStep <> nextStep, PT := stepDelay);
IF stepTimer.Q THEN
	currentStep := nextStep;
	stepTimer(IN := FALSE);
END_IF
END_PROGRAM
