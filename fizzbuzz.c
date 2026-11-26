#include <stdio.h>

void println(char string_[]);

int main(void) {
    for (int i = 0; i <= 100; i++) {
		if (i % 3 == 0 && i % 5 == 0)
            println("FizzBuzz");
		else if (i % 3 == 0)
            println("Fizz");
		else if (i % 5 == 0)
            println("Buzz");
		else
            printf("%d\n", i);
    }
}

void println(char string_[]) {
    printf("%s\n", string_);
}
