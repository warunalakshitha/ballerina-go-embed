// Package birpayload encodes compiled Ballerina packages (BIR) into a single
// byte slice and decodes them back. The build step writes the payload to a
// file that the application embeds with go:embed, so the final executable
// needs no Ballerina compiler and no .bal sources at run time.
//
// Format: [uint32 BE count] ([uint32 BE length] [BIR bytes])*
package birpayload

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/ballerina-nutcracker/ballerina/bir"
	bircodec "github.com/ballerina-nutcracker/ballerina/bir/codec"
	balctx "github.com/ballerina-nutcracker/ballerina/context"
	"github.com/ballerina-nutcracker/ballerina/semtypes"
)

// Encode serializes pkgs, which must be in dependency order.
func Encode(pkgs []*bir.BIRPackage, tyEnv semtypes.Env) ([]byte, error) {
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no BIR packages to encode")
	}
	buf := binary.BigEndian.AppendUint32(nil, uint32(len(pkgs)))
	for _, pkg := range pkgs {
		data, err := bircodec.Marshal(tyEnv, pkg)
		if err != nil {
			return nil, fmt.Errorf("serializing %s: %w", pkg.PackageID.PkgName.Value(), err)
		}
		if len(data) > math.MaxUint32 {
			return nil, fmt.Errorf("BIR package %s too large", pkg.PackageID.PkgName.Value())
		}
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(data)))
		buf = append(buf, data...)
	}
	return buf, nil
}

// Decode deserializes a payload produced by Encode. The returned packages
// keep their dependency order and share the returned type environment.
func Decode(payload []byte) ([]*bir.BIRPackage, semtypes.Env, error) {
	if len(payload) < 4 {
		return nil, nil, fmt.Errorf("payload too short")
	}
	tyEnv := semtypes.CreateTypeEnv()
	cx := balctx.NewCompilerContext(balctx.NewCompilerEnvironment(tyEnv, balctx.TraceOff))

	count := int(binary.BigEndian.Uint32(payload))
	pos := 4
	pkgs := make([]*bir.BIRPackage, 0, count)
	for i := range count {
		if pos+4 > len(payload) {
			return nil, nil, fmt.Errorf("truncated at package %d", i)
		}
		n := int(binary.BigEndian.Uint32(payload[pos:]))
		pos += 4
		if pos+n > len(payload) {
			return nil, nil, fmt.Errorf("truncated BIR at package %d", i)
		}
		pkg, err := bircodec.Unmarshal(cx, payload[pos:pos+n])
		if err != nil {
			return nil, nil, fmt.Errorf("deserializing package %d: %w", i, err)
		}
		pos += n
		pkgs = append(pkgs, pkg)
	}
	if pos != len(payload) {
		return nil, nil, fmt.Errorf("unexpected trailing payload data")
	}
	return pkgs, tyEnv, nil
}
