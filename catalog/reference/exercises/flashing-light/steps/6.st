PROGRAM PLC_PRG
VAR
	flash : BLINK;
	warn : BLINK;
END_VAR

flash(ENABLE := TRUE, TIMELOW := T#1S, TIMEHIGH := T#200MS);
lGreen := flash.OUT;

warn(ENABLE := TRUE, TIMELOW := T#250MS, TIMEHIGH := T#250MS);
lAmber := warn.OUT AND cartonAtStart;
END_PROGRAM
