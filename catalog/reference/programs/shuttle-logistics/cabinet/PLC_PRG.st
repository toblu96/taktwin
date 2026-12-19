(* Takes loads from the infeed to their docks on Start: the infeed brings each load up to its
   stop, a long one there is a pallet, and the shuttle at the pick-up takes it on and carries
   it to its dock, pallets to P on the outer straight and boxes to A. The docks run all the
   while, and take the loads away. Only one shuttle at a time may be in the zone where the two
   back straights meet.

   Stop takes no more loads on: the shuttles deliver what they carry and go back to the
   pick-up, and the station then asks for Start again.

   An emergency stop takes the power from the shuttles and the conveyors until it is released
   and Reset is pressed: the chain then waits for Start again, and each shuttle goes on from
   where it was. *)
PROGRAM PLC_PRG
VAR
	currentStep : INT;      (* the step the chain is in: the simulation shows it *)
	nextStep : INT;         (* the step it goes to next *)
	stepDelay : TIME;       (* how long it waits before it goes there *)
	stepTimer : TON;

	shuttle1 : Shuttle;
	shuttle2 : Shuttle;
	shuttle3 : Shuttle;
	zoneBusy : BOOL;      (* a shuttle is in the zone *)
	takes : BOOL;         (* a shuttle takes the load at the stop *)
	tail : F_TRIG;        (* the load being taken has left the stop's sensor *)
	passed : BOOL;        (* the load being taken is past the stop *)
	letGo : TOF;          (* the stop stays down a moment longer, until the tail is clear *)
	running : BOOL;
	loadReady : BOOL;
END_VAR

infeedRun := FALSE;
dockARun := FALSE;
dockPRun := FALSE;
lStart := FALSE;
lReset := NOT powerOk;
lGreen := currentStep >= 20;
lAmber := currentStep = 30 OR NOT powerOk;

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

	20: (* Running: loads are taken from the infeed to their docks *)
		IF NOT stop THEN
			nextStep := 30;
			stepDelay := T#0ms;
		END_IF

	30: (* Stopping: the shuttles deliver what they carry and go back to the pick-up *)
		IF start THEN
			nextStep := 20;
			stepDelay := T#0ms;
		ELSIF shuttle1.state <= 10 AND shuttle2.state <= 10 AND shuttle3.state <= 10 THEN
			nextStep := 10;
			stepDelay := T#0ms;
		END_IF
END_CASE

running := currentStep >= 20 AND powerOk;
loadReady := currentStep = 20 AND loadAtStop;

(* Each shuttle in turn: the zone is free for the first that asks for it in a cycle. *)
shuttle1(markL := s1MarkL, markR := s1MarkR, loadL := s1LoadL, loadR := s1LoadR, run := running,
	loadReady := loadReady, isPallet := longLoad, zoneFree := NOT zoneBusy);
IF shuttle1.entersZone THEN zoneBusy := TRUE; END_IF
IF shuttle1.leavesZone THEN zoneBusy := FALSE; END_IF
shuttle2(markL := s2MarkL, markR := s2MarkR, loadL := s2LoadL, loadR := s2LoadR, run := running,
	loadReady := loadReady, isPallet := longLoad, zoneFree := NOT zoneBusy);
IF shuttle2.entersZone THEN zoneBusy := TRUE; END_IF
IF shuttle2.leavesZone THEN zoneBusy := FALSE; END_IF
shuttle3(markL := s3MarkL, markR := s3MarkR, loadL := s3LoadL, loadR := s3LoadR, run := running,
	loadReady := loadReady, isPallet := longLoad, zoneFree := NOT zoneBusy);
IF shuttle3.entersZone THEN zoneBusy := TRUE; END_IF
IF shuttle3.leavesZone THEN zoneBusy := FALSE; END_IF

s1Drive := shuttle1.drive;
s1Branch := shuttle1.branch;
s1RollL := shuttle1.rollL;
s1RollR := shuttle1.rollR;
s2Drive := shuttle2.drive;
s2Branch := shuttle2.branch;
s2RollL := shuttle2.rollL;
s2RollR := shuttle2.rollR;
s3Drive := shuttle3.drive;
s3Branch := shuttle3.branch;
s3RollL := shuttle3.rollL;
s3RollR := shuttle3.rollR;

(* The infeed brings a load up to the stop, and hands it over while a shuttle takes it. The
   stop comes up again as soon as that load is past it, and the infeed stops when the next one
   reaches it. The feeder leaves a metre between loads, so the long-load sensor sees only the
   load at the stop. *)
takes := shuttle1.takesLoad OR shuttle2.takesLoad OR shuttle3.takesLoad;
tail(CLK := loadAtStop);
IF NOT takes THEN
	passed := FALSE;
ELSIF tail.Q THEN
	passed := TRUE;
END_IF
letGo(IN := takes AND NOT passed, PT := T#400ms);
releaseStop := letGo.Q;
infeedRun := running AND (NOT loadAtStop OR takes AND NOT passed);
dockARun := running;
dockPRun := running;

(* The chain moves on: once nextStep differs from currentStep, it waits stepDelay, and then
   goes there. *)
stepTimer(IN := currentStep <> nextStep, PT := stepDelay);
IF stepTimer.Q THEN
	currentStep := nextStep;
	stepTimer(IN := FALSE);
END_IF
END_PROGRAM
