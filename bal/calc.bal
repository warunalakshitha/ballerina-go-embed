import ballerina/io;
import ballerina/lang.'float as floats;
import ballerina/math.vector;

public type Result record {|
    int sum;
    float distance;
|};

public function calculate(int a, int b) returns Result {
    io:println(string `[bal] calculate(${a}, ${b})`);
    float distance = vector:euclideanDistance([<float>a, <float>b], [0.0, 0.0]);
    return {sum: a + b, distance: floats:round(distance, 3)};
}
