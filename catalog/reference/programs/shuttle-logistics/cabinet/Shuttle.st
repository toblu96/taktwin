(* Drives one shuttle round the loop: to the pick-up at the infeed, where it takes the load
   waiting at the stop onto its deck, to the dock for that load, where it rolls it off, and
   through the zone where the two back straights meet, back to the pick-up.

   Its sensors underneath see the floor markers: one in the middle of the track, which both
   see, where it stops at the pick-up and at each dock, and one at the side, which only one
   sees: at the left where it enters the zone, at the right where it leaves it. A marker is
   counted as the shuttle reaches it, so the one it starts on or stands on is not counted
   again as it drives off.

   The zone holds one shuttle at a time. One that reaches its entry while another is in it
   waits there. The step chain says whether the zone is free, and learns from entersZone and
   leavesZone when a shuttle takes it and when it gives it back.

   The steps:
     5  to the pick-up        10  at the pick-up, waiting for a load
    20  taking the load on    30  to its dock
    40  rolling it off        50  to the zone
    55  waiting at the zone   60  in the zone *)
FUNCTION_BLOCK Shuttle
VAR_INPUT
	markL : BOOL;       (* floor marker at the left *)
	markR : BOOL;       (* floor marker at the right *)
	loadL : BOOL;       (* load at the left end of the deck *)
	loadR : BOOL;       (* load at the right end of the deck *)
	run : BOOL;         (* it may drive *)
	loadReady : BOOL;   (* a load waits at the infeed's stop for a shuttle *)
	isPallet : BOOL;    (* that load is a pallet *)
	zoneFree : BOOL;    (* no other shuttle is in the zone *)
END_VAR
VAR_OUTPUT
	drive : BOOL;
	branch : BOOL;      (* take the branch to the pallet dock *)
	rollL : BOOL;       (* rollers to the left *)
	rollR : BOOL;       (* rollers to the right *)
	takesLoad : BOOL;   (* asks the infeed to hand its load over *)
	toDock : BOOL;      (* rolls a load off at a dock *)
	entersZone : BOOL;  (* takes the zone, for this cycle *)
	leavesZone : BOOL;  (* gives the zone back, for this cycle *)
	state : INT := 5;
END_VAR
VAR
	pallet : BOOL;      (* what it carries is a pallet *)
	middle : R_TRIG;
	left : R_TRIG;
	right : R_TRIG;
	rolledOff : TON;
END_VAR

middle(CLK := markL AND markR);
left(CLK := markL AND NOT markR);
right(CLK := markR AND NOT markL);

drive := FALSE;
rollL := FALSE;
rollR := FALSE;
takesLoad := FALSE;
toDock := FALSE;
entersZone := FALSE;
leavesZone := FALSE;

CASE state OF
	5: (* To the pick-up *)
		drive := run;
		IF middle.Q THEN
			state := 10;
		END_IF

	10: (* At the pick-up: a load waits at the stop *)
		IF loadReady AND run THEN
			pallet := isPallet;
			state := 20;
		END_IF

	20: (* Taking the load on: the rollers run left until it reaches the deck's left end *)
		takesLoad := TRUE;
		rollL := TRUE;
		IF loadL THEN
			state := 30;
		END_IF

	30: (* To its dock: the branch leads to the pallet dock *)
		drive := run;
		IF middle.Q THEN
			state := 40;
		END_IF

	40: (* Rolling it off: boxes to the left, onto dock A; pallets to the right, onto dock P *)
		toDock := TRUE;
		rollL := NOT pallet;
		rollR := pallet;
		IF rolledOff.Q THEN
			state := 50;
		END_IF

	50: (* To the zone *)
		drive := run;
		IF left.Q THEN
			IF zoneFree THEN
				entersZone := TRUE;
				state := 60;
			ELSE
				state := 55;
			END_IF
		END_IF

	55: (* Waiting at the zone's entry *)
		IF zoneFree THEN
			entersZone := TRUE;
			state := 60;
		END_IF

	60: (* In the zone, until it leaves it *)
		drive := run;
		IF right.Q THEN
			leavesZone := TRUE;
			state := 5;
		END_IF
END_CASE

(* The deck is clear once neither end sees the load, and the dock has taken it a moment later. *)
rolledOff(IN := state = 40 AND NOT loadL AND NOT loadR, PT := T#2s);
branch := pallet;
END_FUNCTION_BLOCK
