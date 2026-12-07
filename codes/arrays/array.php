<?php
$marks = array(80, 90, 75, 85, 95);
echo "Array elements: ";
foreach ($marks as $mark) {
    echo $mark . " ";
}

echo "Accessing specific elements: ";
echo $marks[0];
echo $marks[2];
echo PHP_EOL;
echo "Length of array: " . count($marks);

echo PHP_EOL;
echo "Enter marks in array:";
for ($i = 0; $i < 5; $i++) {
    echo PHP_EOL;
    echo "Enter mark for subject $i: ";
    $marks[$i] = (int)readline();
}


$student = [
    "name" => "Anshika",
    "age" => 23,
    "marks" => 90
];

echo $student["name"];
?>