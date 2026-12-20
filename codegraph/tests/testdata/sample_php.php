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

enum Status: string
{
    case Active = 'active';

    public function label(): string
    {
        return strtoupper($this->value);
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
        Status::from('active');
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
    $svc?->find(4);
    helper(2);
    \App\helper(3);
    Util\format(5);
}
