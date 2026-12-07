
<?php

function add($a, $b) {
    return $a + $b;
}

$result = add(10, 20);

echo "Sum: " . $result;


function subtract($a, $b) {
    return $a - $b;
}
    $result= subtract(20,10);
    echo "Subtraction: " . $result;

function calculate($a, $b) {
    $sum = $a + $b;
    $difference = $a - $b;

    return [
        "sum" => $sum,
        "difference" => $difference
    ];
}

$result = calculate(20, 10);

echo "Sum: " . $result["sum"] . "\n";
echo "Difference: " . $result["difference"];

function greet($name) {
    echo "Hello " . $name;
}

greet("Anshika");


?>