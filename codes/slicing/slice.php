<?php
//TO BE NOTED- SLICING ISN'T EXACTLY A DIFFERENT TOPIC IN PHP SINCE PHP HAS A FLEXIBLE ARRAY BUT WE DO USE SOME ARRAY_SLICE
$marks = [80, 90, 75];

$marks[] = 85; 

array_push($marks, 95);

unset($marks[1]);

print_r($marks);
?>