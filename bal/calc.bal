// Arithmetic that Go calls into. Uses langlibs (lang.int, lang.float),
// stdlibs (ballerina/io, ballerina/math.vector) and calls back into Go
// through an external function.

import ballerina/io;
import ballerina/lang.'float as floats;
import ballerina/lang.'int as ints;
import ballerina/math.vector;

# Result returned to Go.
public type Result record {|
    int sum;
    int product;
    string hex;
    float distance;
    float norm;
    float scaled;
|};

# Implemented in Go (see go/main.go) and registered with the runtime.
function goScale(float x) returns float = external;

# Called from Go.
public function calculate(int a, int b) returns Result {
    io:println(string `  [bal] calculate(${a}, ${b})`);

    float[] point = [<float>a, <float>b];
    float distance = vector:euclideanDistance(point, [0.0, 0.0]);
    float norm = vector:vectorNorm(point, vector:L1);

    io:println(string `  [bal] calling Go: goScale(${distance})`);
    float scaled = goScale(distance);
    io:println(string `  [bal] Go returned ${scaled}`);

    return {
        sum: a + b,
        product: a * b,
        hex: ints:toHexString(a * b),
        distance: floats:round(distance, 3),
        norm,
        scaled: floats:round(scaled, 3)
    };
}
