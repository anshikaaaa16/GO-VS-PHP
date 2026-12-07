<?php
echo "1.For Loop";
echo PHP_EOL;
for ($i = 1; $i < 5; $i++) {
    echo "The number is: $i";
    echo PHP_EOL;
}

echo "2.While Loop";
echo PHP_EOL;
$i = 1;
while ($i < 5) {
    echo "The number is: $i";
    echo PHP_EOL;
    $i++;
}

echo "3.Do-While Loop";
echo PHP_EOL;
$i = 1;
do {
    echo "The number is: $i";
    echo PHP_EOL;
    $i++;
} while ($i < 5);

?>