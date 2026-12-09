// Package birpayload packs compiled Ballerina packages (BIR) into one byte
// slice and back: [uint32 count] ([uint32 len] [BIR])*, big endian.
package birpayload

import (
	"encoding/binary"

	"github.com/ballerina-nutcracker/ballerina/bir"
	bircodec "github.com/ballerina-nutcracker/ballerina/bir/codec"
	balctx "github.com/ballerina-nutcracker/ballerina/context"
	"github.com/ballerina-nutcracker/ballerina/semtypes"
)

func Encode(pkgs []*bir.BIRPackage, tyEnv semtypes.Env) ([]byte, error) {
	buf := binary.BigEndian.AppendUint32(nil, uint32(len(pkgs)))
	for _, pkg := range pkgs {
		data, err := bircodec.Marshal(tyEnv, pkg)
		if err != nil {
			return nil, err
		}
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(data)))
		buf = append(buf, data...)
	}
	return buf, nil
}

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
