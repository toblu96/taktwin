PROGRAM PLC_PRG
VAR
	currentStep : INT;
END_VAR

CASE currentStep OF
	0: (* wait for a carton and Start *)
		beltRun := FALSE;
		lGreen := FALSE;
		lStart := cartonAtStart;
		IF cartonAtStart AND start THEN
			currentStep := 10;
		END_IF

	10: (* run it to the end *)
		lStart := FALSE;
		beltRun := TRUE;
		IF cartonAtEnd THEN
			currentStep := 20;
		END_IF

	20: (* wait until it is taken away *)
		beltRun := FALSE;
		lGreen := TRUE;
		IF NOT cartonAtEnd THEN
			currentStep := 0;
		END_IF
END_CASE
END_PROGRAM
