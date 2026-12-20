#include <iostream>
#include <vector>

class Engine {
public:
    void start() {
        std::cout << "Engine started" << std::endl;
        init();
    }

private:
    void init() {
        // init logic
    }
};

struct Data {
    int id;
};

int main() {
    Engine e;
    e.start();
    return 0;
}
