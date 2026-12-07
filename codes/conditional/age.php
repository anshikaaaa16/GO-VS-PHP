<?php

echo "Enter your age: ";
$age =(int)readline();

if ($age < 18 && $age > 0) {
    echo "You are not eligible to vote";
} elseif ($age >= 18 && $age < 65) {
    echo "You are eligible to vote";
} else {
    echo "Invalid age";
}

$day = 3;

switch ($day) {
    case 1:
        echo "Monday";
        break;

    case 2:
        echo "Tuesday";
        break;

    case 3:
        echo "Wednesday";
        break;

    default:
        echo "Invalid day";
}
?>