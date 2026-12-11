(* Tracks each parcel on the sorting belt by the counts of its encoder, from where the light
   barrier B1 at the start of the belt sees it come in, and works the diverter of its
   destination as the parcel gets there. The encoder gives a pulse each 100 mm of belt, and
   each edge of its track A is a count: one count is 50 mm.

   The queue holds the parcels on the belt, the oldest first: the count at which each one's
   front and back passed B1, and where it goes. The scanner says where as a parcel leaves
   it: the code read, or the reject chute for a label it could not read. A parcel the queue
   has no destination for by the time it reaches a diverter runs on to the reject chute too.

   The diverters, as far from B1 as the counts say:
     A  the pop-up transfer rises once the parcel's middle is over its deck, and lowers
        again when the rollers have run it off onto the branch belt;
     B  the pusher pushes just before the parcel's middle is in front of its blade, as the
        parcel goes on moving while it is pushed;
     C  the swing arm swings in before the parcel's front reaches it and out once its back
        is past the arm, unless another parcel is in its way. *)
FUNCTION_BLOCK Sorter
VAR_INPUT
	parcelIn : BOOL;    (* B1: a parcel at the start of the belt *)
	encA : BOOL;        (* the encoder's tracks *)
	encB : BOOL;
	atScanner : BOOL;   (* a parcel under the scanner *)
	codeRead : BOOL;    (* the scanner has read a code *)
	code1 : BOOL;       (* the code it read, bit 0 *)
	code2 : BOOL;       (* and bit 1 *)
	deckUp : BOOL;
	pusherBack : BOOL;
	pusherOut : BOOL;
	armIn : BOOL;
	clear : BOOL;       (* forget every parcel, as after an emergency stop *)
END_VAR
VAR_OUTPUT
	raiseDeck : BOOL;
	push : BOOL;
	swingIn : BOOL;
	parcels : INT;      (* how many parcels are on the belt *)
END_VAR
VAR
	pos : DINT;                      (* how far the belt has run, in counts *)
	head : ARRAY[0..15] OF DINT;     (* the count at which a parcel's front passed B1 *)
	tail : ARRAY[0..15] OF DINT;     (* and its back *)
	dest : ARRAY[0..15] OF INT;      (* 0 not read yet, 1 A, 2 B, 3 C, 4 reject *)
	done : ARRAY[0..15] OF BOOL;     (* its diverter has worked on it *)
	first : INT;                     (* where the oldest parcel is in the queue *)
	count : INT;                     (* how many there are *)
	k, i : INT;
	mid : DINT;                      (* the count at which a parcel's middle passed B1 *)
	code : INT;
	read : BOOL;                     (* the scanner read a code for the parcel under it *)
	wantPush, armWanted, armBlocked : BOOL;
	rising : R_TRIG;
	falling : F_TRIG;
	comeIn : R_TRIG;
	leftScanner : F_TRIG;
	deckTimer : TON;
	deckBusy : BOOL;
	pushing : BOOL;
END_VAR
VAR CONSTANT
	SIZE : INT := 16;
	AT_DECK : DINT := 27;     (* B1 to the middle of the deck: 1350 mm *)
	AT_PUSHER : DINT := 51;   (* B1 to the middle of the blade: 2550 mm *)
	AT_ARM : DINT := 75;      (* B1 to the pivot of the swing arm: 3750 mm *)
	ARM_REACH : DINT := 22;   (* how far past its pivot the arm reaches, with room: 1100 mm *)
	AT_END : DINT := 105;     (* past the end of the belt *)
END_VAR

IF clear THEN
	count := 0;
	read := FALSE;
	deckBusy := FALSE;
	pushing := FALSE;
END_IF

(* The belt's position: each edge of track A is a count. Track B is a quarter of a pulse
   behind A, so as the belt runs forward it is off when A comes on and on when A goes off;
   running back it is the other way round. Counting both edges of A gives B a quarter of a
   pulse, 25 mm, to change after A, which leaves the PLC time to see each edge on its own. *)
rising(CLK := encA);
falling(CLK := encA);
IF rising.Q THEN
	IF encB THEN
		pos := pos - 1;
	ELSE
		pos := pos + 1;
	END_IF
END_IF
IF falling.Q THEN
	IF encB THEN
		pos := pos + 1;
	ELSE
		pos := pos - 1;
	END_IF
END_IF

(* A parcel comes in: its front is at B1 now, and its back once B1 is free again. *)
comeIn(CLK := parcelIn);
IF comeIn.Q AND count < SIZE THEN
	k := (first + count) MOD SIZE;
	head[k] := pos;
	tail[k] := pos;
	dest[k] := 0;
	done[k] := FALSE;
	count := count + 1;
END_IF
IF parcelIn AND count > 0 THEN
	tail[(first + count - 1) MOD SIZE] := pos;
END_IF

(* The scanner: the code it reads while a parcel is under it belongs to the oldest parcel
   that has none yet, as it leaves. *)
IF codeRead THEN
	read := TRUE;
	code := 0;
	IF code1 THEN
		code := code + 1;
	END_IF
	IF code2 THEN
		code := code + 2;
	END_IF
END_IF
leftScanner(CLK := atScanner);
IF leftScanner.Q THEN
	FOR i := 0 TO count - 1 DO
		k := (first + i) MOD SIZE;
		IF dest[k] = 0 THEN
			IF read AND code >= 1 AND code <= 3 THEN
				dest[k] := code;
			ELSE
				dest[k] := 4;
			END_IF
			EXIT;
		END_IF
	END_FOR
	read := FALSE;
END_IF

(* Each parcel, where it is now. *)
wantPush := FALSE;
armWanted := FALSE;
armBlocked := FALSE;
FOR i := 0 TO count - 1 DO
	k := (first + i) MOD SIZE;
	mid := (head[k] + tail[k]) / 2;
	CASE dest[k] OF
		1: (* A: the deck rises under the parcel's middle *)
			IF NOT done[k] AND NOT deckBusy AND pos >= mid + AT_DECK AND pos <= mid + AT_DECK + 4 THEN
				deckBusy := TRUE;
				done[k] := TRUE;
			END_IF
		2: (* B: the pusher pushes just before the middle is in front of the blade *)
			IF NOT done[k] AND pos >= mid + AT_PUSHER - 3 AND pos <= mid + AT_PUSHER THEN
				wantPush := TRUE;
				done[k] := TRUE;
			END_IF
		3: (* C: the arm is in from before the front reaches it until the back is past it *)
			IF pos >= head[k] + AT_ARM - 2 AND pos <= tail[k] + AT_ARM + ARM_REACH THEN
				armWanted := TRUE;
			END_IF
	END_CASE
	(* Any other parcel in the arm's reach keeps it from swinging in. *)
	IF dest[k] <> 3 AND pos >= head[k] + AT_ARM - 4 AND pos <= tail[k] + AT_ARM + ARM_REACH THEN
		armBlocked := TRUE;
	END_IF
END_FOR

(* A parcel that has run off the end of the belt, or was sorted long before, leaves the
   queue. *)
WHILE count > 0 AND pos > tail[first] + AT_END DO
	first := (first + 1) MOD SIZE;
	count := count - 1;
END_WHILE
parcels := count;

(* A: the deck stays up until its rollers have run the parcel off. *)
deckTimer(IN := deckBusy AND deckUp, PT := T#1500ms);
IF deckTimer.Q THEN
	deckBusy := FALSE;
END_IF
raiseDeck := deckBusy;

(* B: one push, out and back. *)
IF wantPush AND pusherBack THEN
	pushing := TRUE;
END_IF
IF pusherOut THEN
	pushing := FALSE;
END_IF
push := pushing;

(* C: in while its parcel passes, unless swinging in would hit another. *)
swingIn := armWanted AND (armIn OR NOT armBlocked);
END_FUNCTION_BLOCK
