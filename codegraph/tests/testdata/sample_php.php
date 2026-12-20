<?php

namespace App;

interface Repository
{
    public function find(int $id);
}

trait Loggable
{
    public function log(string $msg): void
    {
        echo strtoupper($msg);
    }
}

class UserService implements Repository
{
    use Loggable;

    public function find(int $id)
    {
        $this->log("finding");
        return $this->load($id);
    }

    private function load(int $id)
    {
        return helper($id);
    }
}

function helper(int $id): int
{
    return $id + 1;
}

function main(): void
{
    $svc = new UserService();
    $svc->find(1);
    helper(2);
}
