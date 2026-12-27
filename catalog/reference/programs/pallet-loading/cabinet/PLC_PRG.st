(* Loads one pallet on Start: pushes an empty pallet out of the magazine, runs it to the stop,
   clamps it, sets eight cartons onto it in two layers of four, and runs it to the end of the
   conveyor. Start with a full pallet at the end unloads it: runs it back past the stop, then
   forward against it, clamps it, takes the cartons off, the upper layer first, sets each onto
   the belt where it waits to be taken away, and runs the empty pallet to the end.

   Each step sets the outputs it needs, says the step to go to and how long to wait first.
   An emergency stop takes the power from the actuators until it is released and Reset is
   pressed. Start then clears up first: the gantry goes home, its mast first, and the
   conveyor runs what is left on it to the end, to be taken away there. A pallet that was
   only half out of the magazine has to be taken away by hand, which Reset confirms.
   A step that waits longer than its limit is a fault: the motors stop, and the chain stays in
   that step until Reset lets it go on from there.

   The start lamp is on only when Start does something. The amber light says what is wrong:
     on                             there is something to do: fill the magazine, bring a
                                    carton, or take away the carton or the pallet that waits
     on, with the reset lamp        no power: release the emergency stop and press Reset
     flashing, with the reset lamp  a step waited too long, or in step 650 a pallet is half
                                    out of the magazine: see to it, then press Reset
     flashing, with the start lamp  a run was cut short: Start clears up after it

   The motors and the go signals of the gantry are off unless a step switches them on; the
   vacuum and the positions the axes are to drive to stay as the steps set them.

   The gantry's positions, by number:
     bridge   (xTarget): 0 pick place, 1 left half of the pallet, 2 right half
     carriage (yTarget): 0 pick place, 1 front row, 2 rear row
     mast     (zTarget): 0 up, 1 pick height, 2 first layer, 3 second layer *)
PROGRAM PLC_PRG
VAR CONSTANT
	SET_UP : TIME := T#100ms;    (* how long a position number stands before its go signal *)
	GO_ON : TIME := T#200ms;     (* how long the go signal stands before the axis answers it *)
	FULL_RUN : TIME := T#30s;    (* how long a pallet may take along the conveyor *)
	SETTLE : TIME := T#3s;       (* from the sensor until the pallet rests against the stop or bumper *)
END_VAR
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	nextStep : INT;         (* the step it goes to next *)
	stepDelay : TIME;       (* how long it waits before it goes there *)
	stepTimer : TON;

	xTarget, yTarget, zTarget : INT;   (* where each axis is to go *)
	cartons : INT;                     (* how many cartons are on the pallet *)
	place : INT;                       (* the place of the next carton in its layer, 0 to 3 *)

	limit : TIME;           (* how long the step may wait, 0 for as long as it takes *)
	limitTimer : TON;
	fault : BOOL;           (* a step waited too long *)
	cutShort : BOOL;        (* a run ended without power: its pallet may be on the conveyor *)
	halfOut : BOOL;         (* it ended while the pusher was pushing a pallet out *)
	notFull : BOOL;         (* the pallet at the end is not a full one, so it is not unloaded *)
	beltTimer : TON;        (* how long no carton has come onto the belt *)
	clearTimer : TON;       (* how long the conveyor has been clearing *)
	flashTimer : TON;
	flash : BOOL;           (* half a second on, half a second off *)
END_VAR

flashTimer(IN := NOT flashTimer.Q, PT := T#500ms);
IF flashTimer.Q THEN
	flash := NOT flash;
END_IF

(* Without power, start again from the beginning, and remember a run that this cut short. *)
IF NOT powerOk THEN
	IF currentStep >= 20 THEN
		cutShort := TRUE;
	END_IF
	IF currentStep = 20 THEN
		halfOut := TRUE;
	END_IF
	currentStep := 0;
	nextStep := 0;
	fault := FALSE;
END_IF

(* After a fault the motors stop, and all else stays as it is, such as the vacuum that holds a
   carton. Reset gives the step its time again. *)
IF fault AND reset THEN
	fault := FALSE;
	limitTimer(IN := FALSE);
END_IF
IF fault THEN
	conveyorRun := FALSE;
	conveyorBack := FALSE;
	cartonRun := FALSE;
	xGo := FALSE;
	yGo := FALSE;
	zGo := FALSE;
	lStart := FALSE;
	lGreen := FALSE;
	lReset := TRUE;
	lAmber := flash;
	RETURN;
END_IF

(* Off unless a step needs them. *)
conveyorRun := FALSE;
conveyorBack := FALSE;
stopRelease := FALSE;
pushOut := FALSE;
cartonRun := FALSE;
xGo := FALSE;
yGo := FALSE;
zGo := FALSE;
lStart := FALSE;
lReset := NOT powerOk;
lGreen := currentStep >= 15;
lAmber := magEmpty OR NOT powerOk;
limit := T#10s;

(* The belt runs on for a while after the last carton came onto it, and clearing the conveyor
   ends once nothing can be on it any more. *)
beltTimer(IN := currentStep = 100 AND NOT cartonIn, PT := T#15s);
clearTimer(IN := currentStep = 640, PT := T#40s);

CASE currentStep OF
	0: (* Init *)
		vacuum := FALSE;
		clampPallet := FALSE;
		xTarget := 0;
		yTarget := 0;
		zTarget := 0;
		limit := T#0ms;
		IF powerOk THEN
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF

	10: (* Ready: the start lamp asks for Start, when it would do something. Only the pusher
	       has a time limit here, to go back *)
		IF pusherBack THEN
			limit := T#0ms;
		END_IF
		IF NOT palletAtEnd THEN
			notFull := FALSE;
		END_IF
		IF cutShort OR palletIn OR palletAtStop OR NOT (xDone AND yDone AND zDone) THEN
			(* Something is left of an earlier run, or the gantry is not at home *)
			lStart := pusherBack;
			lAmber := flash;
			nextStep := SEL(start AND lStart, 10, 600);
		ELSIF palletAtEnd THEN
			(* A full pallet can be unloaded, once the belt is free. Any other has to go *)
			lStart := pusherBack AND NOT notFull AND NOT cartonAtPick;
			lAmber := lAmber OR notFull OR cartonAtPick;
			cartons := 8;
			nextStep := SEL(start AND lStart, 10, 400);
		ELSE
			lStart := pusherBack;
			cartons := 0;
			nextStep := SEL(start AND lStart, 10, 15);
		END_IF
		stepDelay := T#0ms;

	15: (* Wait for a pallet in the magazine: the amber light asks for one *)
		limit := T#0ms;
		IF NOT magEmpty THEN
			nextStep := 20;
			stepDelay := T#500ms;
		END_IF

	20: (* Push a pallet out of the magazine *)
		pushOut := TRUE;
		IF pusherOut THEN
			nextStep := 30;
			stepDelay := T#0ms;
		END_IF

	30: (* Pusher back, the pallet on the conveyor *)
		IF pusherBack AND palletIn THEN
			nextStep := 40;
			stepDelay := T#0ms;
		END_IF

	40: (* Run the pallet to the stop, and on until it rests against it *)
		limit := FULL_RUN;
		conveyorRun := TRUE;
		IF palletAtStop THEN
			nextStep := 50;
			stepDelay := SETTLE;
		END_IF

	50: (* Clamp it where it is *)
		clampPallet := TRUE;
		IF palletClamped THEN
			nextStep := 100;
			stepDelay := T#0ms;
		END_IF

	100: (* Bring a carton to the pick place. When none comes, the belt stops and the amber
	        light asks for one: the next one that is put onto it starts it again *)
		limit := T#0ms;
		cartonRun := NOT beltTimer.Q;
		lAmber := lAmber OR beltTimer.Q;
		IF cartonAtPick THEN
			nextStep := 110;
			stepDelay := T#1s;
		END_IF

	110: (* Bridge and carriage over the carton: the positions first, the start a moment
	        later, as a drive takes the position number when its go signal comes on *)
		xTarget := 0;
		yTarget := 0;
		nextStep := 115;
		stepDelay := SET_UP;

	115: (* Bridge and carriage set off *)
		xGo := TRUE;
		yGo := TRUE;
		nextStep := 120;
		stepDelay := GO_ON;

	120: (* Until both are there *)
		xGo := TRUE;
		yGo := TRUE;
		IF xDone AND yDone THEN
			nextStep := 130;
			stepDelay := T#0ms;
		END_IF

	130: (* Mast down onto the carton *)
		zTarget := 1;
		nextStep := 135;
		stepDelay := SET_UP;

	135: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 140;
		stepDelay := GO_ON;

	140: (* Until it is down, then take hold *)
		zGo := TRUE;
		IF zDone THEN
			vacuum := TRUE;
			nextStep := 150;
			stepDelay := T#0ms;
		END_IF

	150: (* Holding it: mast up *)
		IF vacuumOk THEN
			zTarget := 0;
			nextStep := 160;
			stepDelay := SET_UP;
		END_IF

	160: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 170;
		stepDelay := GO_ON;

	170: (* Until it is up *)
		zGo := TRUE;
		IF zDone THEN
			nextStep := 180;
			stepDelay := T#0ms;
		END_IF

	180: (* Over its place on the pallet *)
		place := cartons MOD 4;
		xTarget := 1 + place MOD 2;
		yTarget := 1 + place / 2;
		nextStep := 185;
		stepDelay := SET_UP;

	185: (* Bridge and carriage set off *)
		xGo := TRUE;
		yGo := TRUE;
		nextStep := 190;
		stepDelay := GO_ON;

	190: (* Until both are there *)
		xGo := TRUE;
		yGo := TRUE;
		IF xDone AND yDone THEN
			nextStep := 200;
			stepDelay := T#0ms;
		END_IF

	200: (* Down to its layer, and let go *)
		zTarget := 2 + cartons / 4;
		nextStep := 205;
		stepDelay := SET_UP;

	205: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 210;
		stepDelay := GO_ON;

	210: (* Until it is down, then let go *)
		zGo := TRUE;
		IF zDone THEN
			vacuum := FALSE;
			nextStep := 220;
			stepDelay := T#300ms;
		END_IF

	220: (* Mast up again *)
		zTarget := 0;
		nextStep := 225;
		stepDelay := SET_UP;

	225: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 230;
		stepDelay := GO_ON;

	230: (* Until it is up: the next carton, or the pallet is full *)
		zGo := TRUE;
		IF zDone THEN
			cartons := cartons + 1;
			IF cartons < 8 THEN
				nextStep := 100;
			ELSE
				nextStep := 300;
			END_IF
			stepDelay := T#0ms;
		END_IF

	300: (* The pallet is full: let it go, lower the stop and run it to the end, until it rests
	        against the bumper. An unloaded one is not full *)
		limit := FULL_RUN;
		notFull := cartons = 0;
		clampPallet := FALSE;
		stopRelease := TRUE;
		conveyorRun := TRUE;
		IF palletAtEnd THEN
			nextStep := 10;
			stepDelay := SETTLE;
		END_IF

	400: (* Unloading: run the full pallet back, with the stop lowered, until it is past it *)
		limit := FULL_RUN;
		stopRelease := TRUE;
		conveyorBack := TRUE;
		IF palletAtStop THEN
			nextStep := 405;
			stepDelay := T#0ms;
		END_IF

	405: (* On until it is past the stop *)
		stopRelease := TRUE;
		conveyorBack := TRUE;
		IF NOT palletAtStop THEN
			nextStep := 410;
			stepDelay := T#500ms;
		END_IF

	410: (* The stop up again: run the pallet forward against it, and clamp it *)
		limit := FULL_RUN;
		conveyorRun := TRUE;
		IF palletAtStop THEN
			nextStep := 415;
			stepDelay := SETTLE;
		END_IF

	415: (* Clamp it where it is *)
		clampPallet := TRUE;
		IF palletClamped THEN
			nextStep := 420;
			stepDelay := T#0ms;
		END_IF

	420: (* Over the last carton set down, the upper layer first *)
		place := (cartons - 1) MOD 4;
		xTarget := 1 + place MOD 2;
		yTarget := 1 + place / 2;
		nextStep := 425;
		stepDelay := SET_UP;

	425: (* Bridge and carriage set off *)
		xGo := TRUE;
		yGo := TRUE;
		nextStep := 430;
		stepDelay := GO_ON;

	430: (* Until both are there *)
		xGo := TRUE;
		yGo := TRUE;
		IF xDone AND yDone THEN
			nextStep := 440;
			stepDelay := T#0ms;
		END_IF

	440: (* Down onto it, at the height of its layer *)
		zTarget := 2 + (cartons - 1) / 4;
		nextStep := 445;
		stepDelay := SET_UP;

	445: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 450;
		stepDelay := GO_ON;

	450: (* Until it is down, then take hold *)
		zGo := TRUE;
		IF zDone THEN
			vacuum := TRUE;
			nextStep := 460;
			stepDelay := T#0ms;
		END_IF

	460: (* Holding it: mast up *)
		IF vacuumOk THEN
			zTarget := 0;
			nextStep := 465;
			stepDelay := SET_UP;
		END_IF

	465: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 470;
		stepDelay := GO_ON;

	470: (* Until it is up *)
		zGo := TRUE;
		IF zDone THEN
			nextStep := 480;
			stepDelay := T#0ms;
		END_IF

	480: (* Over the pick place on the belt *)
		xTarget := 0;
		yTarget := 0;
		nextStep := 485;
		stepDelay := SET_UP;

	485: (* Bridge and carriage set off *)
		xGo := TRUE;
		yGo := TRUE;
		nextStep := 490;
		stepDelay := GO_ON;

	490: (* Until both are there *)
		xGo := TRUE;
		yGo := TRUE;
		IF xDone AND yDone THEN
			nextStep := 500;
			stepDelay := T#0ms;
		END_IF

	500: (* Down onto the belt, and let go *)
		zTarget := 1;
		nextStep := 505;
		stepDelay := SET_UP;

	505: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 510;
		stepDelay := GO_ON;

	510: (* Until it is down, then let go *)
		zGo := TRUE;
		IF zDone THEN
			vacuum := FALSE;
			nextStep := 520;
			stepDelay := T#300ms;
		END_IF

	520: (* Mast up again *)
		zTarget := 0;
		nextStep := 525;
		stepDelay := SET_UP;

	525: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 530;
		stepDelay := GO_ON;

	530: (* Until it is up *)
		zGo := TRUE;
		IF zDone THEN
			nextStep := 540;
			stepDelay := T#0ms;
		END_IF

	540: (* Once the carton is taken off the belt, which the amber light asks for, the next
	        one, or the empty pallet away *)
		limit := T#0ms;
		lAmber := lAmber OR cartonAtPick;
		IF NOT cartonAtPick THEN
			cartons := cartons - 1;
			IF cartons > 0 THEN
				nextStep := 420;
			ELSE
				nextStep := 300;
			END_IF
			stepDelay := T#0ms;
		END_IF

	600: (* Clearing up: the mast up first, clear of everything *)
		zTarget := 0;
		nextStep := 605;
		stepDelay := SET_UP;

	605: (* The mast sets off *)
		zGo := TRUE;
		nextStep := 610;
		stepDelay := GO_ON;

	610: (* Until it is up *)
		zGo := TRUE;
		IF zDone THEN
			nextStep := 620;
			stepDelay := T#0ms;
		END_IF

	620: (* Then bridge and carriage home *)
		xTarget := 0;
		yTarget := 0;
		nextStep := 625;
		stepDelay := SET_UP;

	625: (* Bridge and carriage set off *)
		xGo := TRUE;
		yGo := TRUE;
		nextStep := 630;
		stepDelay := GO_ON;

	630: (* Until both are there: then see what the earlier run left *)
		xGo := TRUE;
		yGo := TRUE;
		IF xDone AND yDone THEN
			IF halfOut THEN
				nextStep := 650;
			ELSIF cutShort OR palletIn OR palletAtStop THEN
				nextStep := 640;
			ELSE
				nextStep := 10;
			END_IF
			stepDelay := T#0ms;
		END_IF

	640: (* Run the pallet of the earlier run to the end, wherever it is. When none comes and
	        none is seen, there is none *)
		limit := T#50s;
		stopRelease := TRUE;
		conveyorRun := TRUE;
		IF palletAtEnd THEN
			cutShort := FALSE;
			notFull := TRUE;
			nextStep := 10;
			stepDelay := SETTLE;
		ELSIF clearTimer.Q AND NOT palletIn AND NOT palletAtStop THEN
			cutShort := FALSE;
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF

	650: (* A pallet is between the magazine and the conveyor, where no sensor may see it, and
	        the next one would run into it: wait until it is taken away and Reset confirms it *)
		limit := T#0ms;
		lReset := NOT palletIn;
		lAmber := flash;
		IF reset AND NOT palletIn THEN
			cutShort := FALSE;
			halfOut := FALSE;
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF

END_CASE

(* A step that waits longer than its limit is a fault. *)
limitTimer(IN := currentStep = nextStep AND limit > T#0ms, PT := limit);
IF limitTimer.Q THEN
	fault := TRUE;
END_IF

(* The positions the axes are to go to, as numbers in binary. *)
xPos0 := xTarget MOD 2 = 1;
xPos1 := xTarget >= 2;
yPos0 := yTarget MOD 2 = 1;
yPos1 := yTarget >= 2;
zPos0 := zTarget MOD 2 = 1;
zPos1 := zTarget >= 2;

(* The chain moves on: once nextStep differs from currentStep, it waits stepDelay, and then
   goes there. *)
stepTimer(IN := currentStep <> nextStep, PT := stepDelay);
IF stepTimer.Q THEN
	currentStep := nextStep;
	stepTimer(IN := FALSE);
END_IF
END_PROGRAM
