#include "textflag.h"

// What Blackmagic's component calls when something happens. It does so from threads of its own, where Go cannot run, so
// these few instructions only leave a mark that Go looks at. The object is {table, mark}.

// QueryInterface(this CX, iid DX, out R8)
TEXT ·earQuery(SB), NOSPLIT|NOFRAME, $0
	MOVQ CX, (R8)
	XORL AX, AX
	RET

// AddRef and Release: the object lives as long as the program.
TEXT ·earCount(SB), NOSPLIT|NOFRAME, $0
	MOVL $1, AX
	RET

// Notify(this CX, event DX, mode R8): 'sedi' is the mixer that went away.
TEXT ·earNotify(SB), NOSPLIT|NOFRAME, $0
	CMPL DX, $0x73656469
	JNE  done
	MOVL $1, 8(CX)
done:
	XORL AX, AX
	RET

DATA ·earTable+0(SB)/8, $·earQuery(SB)
DATA ·earTable+8(SB)/8, $·earCount(SB)
DATA ·earTable+16(SB)/8, $·earCount(SB)
DATA ·earTable+24(SB)/8, $·earNotify(SB)
GLOBL ·earTable(SB), NOPTR, $32
