(* Sorts parcels on Start: both belts run, and the Sorter function block tracks each parcel
   on the sorting belt and works the diverter of its destination. Stop takes no more parcels
   in: the infeed belt stops, and the sorting belt runs on until the last parcel on it is
   sorted, then the station asks for Start again.

   An emergency stop takes the power from the actuators until it is released and Reset is
   pressed: the chain then starts again from its first step, and the Sorter forgets the
   parcels on the belt, which then run on to the reject chute. *)
PROGRAM PLC_PRG
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	nextStep : INT;         (* the step it goes to next *)
	stepDelay : TIME;       (* how long it waits before it goes there *)
	stepTimer : TON;

	sorter : Sorter;
END_VAR

(* Off unless a step needs them. *)
infeedRun := FALSE;
sorterRun := FALSE;
lStart := FALSE;
lReset := NOT powerOk;
lGreen := currentStep >= 20;
lAmber := currentStep = 30 OR NOT powerOk;

(* Without power, start again from the beginning. *)
IF NOT powerOk THEN
	currentStep := 0;
	nextStep := 0;
END_IF

CASE currentStep OF
	0: (* Init *)
		nextStep := 10;
		stepDelay := T#0ms;

	10: (* Ready: the start lamp asks for Start *)
		lStart := TRUE;
		IF start AND powerOk THEN
			nextStep := 20;
			stepDelay := T#0ms;
		END_IF

	20: (* Sorting: both belts run *)
		infeedRun := TRUE;
		sorterRun := TRUE;
		IF NOT stop THEN
			nextStep := 30;
			stepDelay := T#0ms;
		END_IF

	30: (* Stopping: no more parcels in, the sorting belt runs until it is empty *)
		sorterRun := TRUE;
		IF start THEN
			nextStep := 20;
			stepDelay := T#0ms;
		ELSIF sorter.parcels = 0 THEN
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF
END_CASE

sorter(
	parcelIn := parcelIn, encoder := encCount,
	atScanner := atScanner, codeRead := codeRead, code1 := code1, code2 := code2,
	deckUp := deckUp, pusherBack := pusherBack, pusherOut := pusherOut, armIn := armIn,
	clear := currentStep = 0);
raiseDeck := sorter.raiseDeck;
push := sorter.push;
swingIn := sorter.swingIn;

(* The chain moves on: once nextStep differs from currentStep, it waits stepDelay, and then
   goes there. *)
stepTimer(IN := currentStep <> nextStep, PT := stepDelay);
IF stepTimer.Q THEN
	currentStep := nextStep;
	stepTimer(IN := FALSE);
END_IF
END_PROGRAM
