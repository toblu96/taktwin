(* The controller of an RFID read/write head with a parallel interface: the PLC gives a
   command, an address and four data bits on its outputs, and reads back on its inputs
   whether a tag is there, when the command is done, and the four bits it read.

   Read: set the address, then cmdRead. Once done comes on, q0 to q3 hold the word.
   Write: set the address and d0 to d3, then cmdWrite, and wait for done.
   Without a tag in front of the head a command ends in fault instead. done and fault go
   off again with the command. *)
PROGRAM RfidHead
VAR_INPUT
	cmdRead : BOOL;            (* read the word at the address *)
	cmdWrite : BOOL;           (* write d0 to d3 into the word at the address *)
	a0, a1 : BOOL;             (* the address, 0 to 3 *)
	d0, d1, d2, d3 : BOOL;     (* the word to write, 0 to 15 *)
	tagPresent : BOOL;         (* from the reader: a tag is in front of it *)
	data : REAL;               (* from the reader: the word at the address *)
END_VAR
VAR_OUTPUT
	present : BOOL;            (* a tag is in front of the head *)
	done : BOOL;               (* the command is done *)
	fault : BOOL;              (* there was no tag for the command *)
	q0, q1, q2, q3 : BOOL;     (* the word read, 0 to 15 *)
	address : INT;             (* to the reader *)
	store : INT;               (* to the reader: the word to write *)
	doWrite : BOOL;            (* to the reader: write it now *)
END_VAR
VAR
	transfer : TON;            (* a tag takes a moment to answer *)
	word : INT;
END_VAR

present := tagPresent;
address := BOOL_TO_INT(a0) + 2 * BOOL_TO_INT(a1);
transfer(IN := cmdRead OR cmdWrite, PT := T#40MS);

IF NOT cmdRead AND NOT cmdWrite THEN
	done := FALSE;
	fault := FALSE;
	doWrite := FALSE;
ELSIF transfer.Q AND NOT done AND NOT fault THEN
	IF NOT tagPresent THEN
		fault := TRUE;
	ELSIF cmdWrite THEN
		store := BOOL_TO_INT(d0) + 2 * BOOL_TO_INT(d1) + 4 * BOOL_TO_INT(d2) + 8 * BOOL_TO_INT(d3);
		doWrite := TRUE;
		done := TRUE;
	ELSE
		word := REAL_TO_INT(data);
		q0 := word.0;
		q1 := word.1;
		q2 := word.2;
		q3 := word.3;
		done := TRUE;
	END_IF
END_IF
END_PROGRAM
