import ballerina/io;
import ballerina/lang.'float as floats;
import ballerina/math.vector;

public type Result record {|
    int sum;
    float distance;
    float scaled;
|};

// Implemented in Go (go/calc/calc.go).
function scale(float x) returns float = external;

public function calculate(int a, int b) returns Result {
    io:println(string `[bal] calculate(${a}, ${b})`);
    float distance = floats:round(vector:euclideanDistance([<float>a, <float>b], [0.0, 0.0]), 3);
    return {sum: a + b, distance, scaled: scale(distance)};
}
