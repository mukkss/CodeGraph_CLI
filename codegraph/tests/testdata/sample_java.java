public class Calculator {
    private int value;

    public Calculator(int initial) {
        this.value = initial;
    }

    public int add(int x) {
        return helper(x);
    }

    private int helper(int x) {
        return value + x;
    }
}

interface Computable {
    int compute();
}
