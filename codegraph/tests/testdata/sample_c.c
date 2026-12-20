#include <stdio.h>

struct User {
    int id;
    char* name;
};

void print_user(struct User* u) {
    printf("User %d: %s\n", u->id, u->name);
}

int main() {
    struct User u = {1, "Alice"};
    print_user(&u);
    return 0;
}
