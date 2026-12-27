(* Start runs a carton from the start of the belt to its end, where the green light asks for it
   to be taken away. *)
PROGRAM PLC_PRG
VAR
	currentStep : INT;
	run : BOOL;
END_VAR

run := eStopOk AND powerOk AND stop;
beltRun := FALSE;
lStart := FALSE;
lGreen := FALSE;
lAmber := NOT run;
lReset := NOT powerOk;

CASE currentStep OF
	0: (* Wait for a carton and Start *)
		lStart := cartonAtStart;
		IF cartonAtStart AND start THEN
			currentStep := 10;
		END_IF

	10: (* Run it to the end of the belt *)
		beltRun := run;
		IF cartonAtEnd THEN
			currentStep := 20;
		END_IF

	20: (* Wait until it is taken away *)
		lGreen := TRUE;
		IF NOT cartonAtEnd THEN
			currentStep := 0;
		END_IF
END_CASE
END_PROGRAM
