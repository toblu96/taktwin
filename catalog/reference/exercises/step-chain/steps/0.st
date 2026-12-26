PROGRAM PLC_PRG
VAR
	currentStep : INT;
END_VAR

CASE currentStep OF
	0: (* wait for a carton *)
		beltRun := FALSE;
		IF cartonAtStart THEN
			currentStep := 10;
		END_IF
END_CASE
END_PROGRAM
