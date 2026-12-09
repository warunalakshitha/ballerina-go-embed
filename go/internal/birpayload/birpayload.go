// Package birpayload decodes the compiled Ballerina program (BIR) that
// bal build produces: [uint32 count] ([uint32 len] [BIR])*, big endian.
package birpayload

import (
	"encoding/binary"

	"github.com/ballerina-nutcracker/ballerina/bir"
	bircodec "github.com/ballerina-nutcracker/ballerina/bir/codec"
	balctx "github.com/ballerina-nutcracker/ballerina/context"
	"github.com/ballerina-nutcracker/ballerina/semtypes"
)

func Decode(payload []byte) ([]*bir.BIRPackage, semtypes.Env, error) {
	tyEnv := semtypes.CreateTypeEnv()
	cx := balctx.NewCompilerContext(balctx.NewCompilerEnvironment(tyEnv, balctx.TraceOff))
	count, payload := binary.BigEndian.Uint32(payload), payload[4:]
	pkgs := make([]*bir.BIRPackage, count)
	for i := range pkgs {
		n, rest := binary.BigEndian.Uint32(payload), payload[4:]
		pkg, err := bircodec.Unmarshal(cx, rest[:n])
		if err != nil {
			return nil, nil, err
		}
		pkgs[i], payload = pkg, rest[n:]
	}
	return pkgs, tyEnv, nil
}
