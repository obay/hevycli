package cmdutil

// ReadTOON lets ParseRecord read TOON as well as JSON. It is off in every build, and no
// flag, setting or variable of the environment turns it on: only tests do, until axi, the
// output in TOON, is complete. See "Switched off means refused" in docs/plan.md.
var ReadTOON bool
