<?php
//TO BE NOTED- PHP DOESN'T PROVIDE US THE MEMORY ADDRESS OF A VARIABLE BUT WE CAN USE REFERENCE VARIABLES TO ACHIEVE THE SAME FUNCTIONALITY
$age = 23;
$p = &$age;
echo "Age: " . $age . "\n";
echo "Reference value: " . $p . "\n";
$p = 30;
echo "Updated age: " . $age;
?>