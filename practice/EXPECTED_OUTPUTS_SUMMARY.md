# Expected Outputs Summary

This file contains a quick reference for all expected outputs across practice questions p2-p6.

## P2: REST API Handlers (Books)

### Test Case 1
```
Clean Code
464
The Go Programming Language
380
```

### Test Case 2
```
1984
328
404 Not Found
404 Not Found
```

### Test Case 3
```
Test Book
100
404 Not Found
```

---

## P3: UDP Server (Uppercase Conversion)

### Test Case 1
```
HELLO WORLD
GO PROGRAMMING
TEST MESSAGE
```

### Test Case 2
```
LOWERCASE
UPPERCASE
MIXEDCASE
123 NUMBERS
```

### Test Case 3
```
SINGLE
MULTIPLE WORDS HERE
```

---

## P4: Sliding Window Limiter

### Test Case 1 (windowSize=3, maxRequests=2)
```
1
1
0
1
1
0
1
1
```

### Test Case 2 (windowSize=4, maxRequests=3)
```
1
1
1
0
1
1
```

---

## P5: REST API Handlers (Products)

### Test Case 1
```
Laptop
999.99
Gaming Laptop
1299.99
```

### Test Case 2
```
404 Not Found
Phone
599.99
```

---

## P6: TCP Server (Vowel Removal)

### Test Case 1
```
hll wrld
prgrmmng
tst
```

### Test Case 2
```

Hll Wrld
N Vwls Hr
```

Note: Test case 2 has two empty lines at the beginning (for "aeiou" and "AEIOU" which become empty strings after removing all vowels).

---

## How to Use

1. Implement the solution in the template file
2. Run your solution with the test case
3. Compare your output with the expected output above
4. Check the detailed explanation files (pX-expected-outputY.txt) for step-by-step breakdowns
