<?php

class Student {
    public $name;
    public $age;

    public function increaseAge() {
        $this->age++;
    }
}

$student = new Student();

$student->name = "Anshika";
$student->age = 23;

$student->increaseAge();

echo $student->age;

?>