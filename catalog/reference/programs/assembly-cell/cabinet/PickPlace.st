(* One transfer of a pneumatic pick and place unit: picks a part at one end of its slide and
   sets it down at the other. It rests out, over its outer place, with the cup up.

   With intoNest, it picks at the outer place once canPick says a part waits there, and sets
   the part into the nest. Without, it picks out of the nest and sets the part down outside
   once canPlace says there is room. A rising start begins a transfer; done stays on until
   start goes off again.

   The cup has no sensor down below: its cylinder stops on what it meets, so a transfer gives
   it time to get there. It comes down first and sucks only then, as a cup that sucks on its
   way down takes the part along further down.

   A unit with a gripper that turns parts over holds with its jaws instead of a cup, which hold
   gives the same way. With turnOver as it takes a part, it turns the part over once it is up,
   and turns its empty pads back on the way up after setting it down. *)
FUNCTION_BLOCK PickPlace
VAR_INPUT
	start : BOOL;        (* do one transfer *)
	intoNest : BOOL;     (* TRUE: outer place into the nest, FALSE: nest to the outer place *)
	canPick : BOOL;      (* a part waits where it picks *)
	canPlace : BOOL;     (* there is room where it sets down *)
	atDial : BOOL;       (* slide over the nest *)
	atOuter : BOOL;      (* slide out *)
	up : BOOL;           (* cup up *)
	holding : BOOL;      (* the vacuum switch: the cup holds a part, or the gripper does *)
	turnOver : BOOL;     (* turn the part over on the way: read as the unit takes it *)
	turned : BOOL;       (* turned over *)
	turnedBack : BOOL := TRUE; (* turned back, which a unit that does not turn always is *)
	reset : BOOL;        (* back to rest, as after an emergency stop *)
END_VAR
VAR_OUTPUT
	toDial : BOOL;
	toOuter : BOOL;
	down : BOOL;
	hold : BOOL;         (* vacuum on, or the gripper closed *)
	turn : BOOL;
	busy : BOOL;
	done : BOOL;
	fault : BOOL;        (* the cup did not hold the part: the transfer ended without it *)
END_VAR
VAR
	step : INT;
	last : INT;          (* the step of the last cycle, to start the timer afresh in each *)
	timer : TON;
	go : R_TRIG;
	flip : BOOL;         (* this part is turned over *)
END_VAR

go(CLK := start);
toDial := FALSE;
toOuter := FALSE;

IF reset THEN
	step := 0;
	down := FALSE;
	hold := FALSE;
	turn := FALSE;
	flip := FALSE;
	done := FALSE;
END_IF

CASE step OF
	0: (* At rest *)
		busy := FALSE;
		IF NOT start THEN
			done := FALSE;
		END_IF
		IF go.Q THEN
			busy := TRUE;
			fault := FALSE;
			step := 10;
		END_IF

	10: (* To where it picks *)
		IF intoNest THEN
			toOuter := NOT atOuter;
			IF atOuter AND canPick THEN
				step := 20;
			END_IF
		ELSE
			toDial := NOT atDial;
			IF atDial THEN
				step := 20;
			END_IF
		END_IF

	20: (* Cup down onto the part *)
		down := TRUE;
		IF timer.Q THEN
			step := 30;
		END_IF

	30: (* Take hold of it *)
		hold := TRUE;
		IF holding THEN
			flip := turnOver;
			step := 40;
		ELSIF timer.Q THEN
			fault := TRUE;
			hold := FALSE;
			step := 80;
		END_IF

	40: (* Lift it *)
		down := FALSE;
		IF up THEN
			step := SEL(flip, 50, 45);
		END_IF

	45: (* Turn it over *)
		turn := TRUE;
		IF turned THEN
			step := 50;
		END_IF

	50: (* To where it sets down *)
		IF intoNest THEN
			toDial := NOT atDial;
			IF atDial THEN
				step := 60;
			END_IF
		ELSE
			toOuter := NOT atOuter;
			IF atOuter AND canPlace THEN
				step := 60;
			END_IF
		END_IF

	60: (* Down with it *)
		down := TRUE;
		IF timer.Q THEN
			step := 70;
		END_IF

	70: (* Let go *)
		hold := FALSE;
		IF NOT holding AND timer.Q THEN
			step := 80;
		END_IF

	80: (* Up, turning the empty pads back *)
		down := FALSE;
		turn := FALSE;
		IF up AND turnedBack THEN
			step := 90;
		END_IF

	90: (* Back out to rest *)
		toOuter := NOT atOuter;
		IF atOuter THEN
			done := TRUE;
			step := 0;
		END_IF
END_CASE

(* The steps that wait a while: down for 0.7 s, taking hold 1 s at most, letting go 0.2 s. *)
IF step <> last THEN
	timer(IN := FALSE);
	last := step;
END_IF
CASE step OF
	20, 60: timer(IN := TRUE, PT := T#700ms);
	30: timer(IN := TRUE, PT := T#1s);
	70: timer(IN := TRUE, PT := T#200ms);
	ELSE
		timer(IN := FALSE);
END_CASE
END_FUNCTION_BLOCK
