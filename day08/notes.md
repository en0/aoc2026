# Given Example

```
Step 1:
abcde
^    v
abcdea

Step 2:
abcdea
 ^^   vv
abcdeacb

Step 3:
abcdeacb
  ^^^   vvv
abcdeacbedc

Step 4:
abcdeacbedc
   ^^^^    vvvv
abcdeacbedccaed

Step 5:
abcdeacbedccaed
    ^^^^^      vvvvv
abcdeacbedccaedebcae

Step 6:
abcdeacbedccaedebcae
     ^^^^^^         vvvvvv
abcdeacbedccaedebcaecdebca

Step 7:
abcdeacbedccaedebcaecdebca
      ^^^^^^^             vvvvvvv
abcdeacbedccaedebcaecdebcaaccdebc

Step 8:
abcdeacbedccaedebcaecdebcaaccdebc
       ^^^^^^^^                  vvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb

Step 9:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb
        ^^^^^^^^^                        vvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccde

Step 10:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccde
         ^^^^^^^^^^                               vvvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccd

Step 11:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccd
          ^^^^^^^^^^^                                       vvvvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
```

---

# Brainstorm

I think i can compute the details of each chunk and maybe unwind them recursivly?

```

Consider the initial string - no chunks.
a b c d e 				       []
^

The first chunk is 5, 1. that's index 5, length of 1
          v
a b c d e a				       [{5, 1}]
  ^ ^

The next chunk is 6, 2. That's index 6, length of 2
            v v
a b c d e a c b                [{5, 1}, {6, 2}]
    ^ ^ ^

This continues...
	            v v v
a b c d e a c b e d c          [{5, 1}, {6, 2}, {8, 3}]
      ^ ^ ^ ^

                      v v v v
a b c d e a c b e d c c a e d  [{5, 1}, {6, 2}, {8, 3}, {11, 4}]
        ^ ^ ^ ^ ^

                              v v v v v
a b c d e a c b e d c c a e d e b c a e  [{5, 1, 0}, {6, 2, 1}, {8, 3, 2}, {11, 4, 3}, {15, 5, 4}]
```

So, with that, can we compute a or b from the other? the growth is linear, and it's based on the
chunk's index, What about a triangular number? will have to adjust for the length of the seed.

```
|  a |  b |
|  1 |  5 | T(a) - (a - 5) -> T(1) - (a - 5) ->  1 - (1 - 5) =  5 = b
|  2 |  6 | T(a) - (a - 5) -> T(2) - (a - 5) ->  3 - (2 - 5) =  6 = b
|  3 |  8 | T(a) - (a - 5) -> T(3) - (a - 5) ->  6 - (3 - 5) =  8 = b
|  4 | 11 | T(a) - (a - 5) -> T(4) - (a - 5) -> 10 - (4 - 5) = 11 = b
|  5 | 15 | T(a) - (a - 5) -> T(5) - (a - 5) -> 15 - (5 - 5) = 15 = b
|  6 | 20 | T(a) - (a - 5) -> T(6) - (a - 5) -> 21 - (6 - 5) = 20 = b
|  7 | 26 | T(a) - (a - 5) -> T(7) - (a - 5) -> 28 - (7 - 5) = 26 = b
|  8 | 33 | T(a) - (a - 5) -> T(8) - (a - 5) -> 36 - (8 - 5) = 33 = b
|  9 | 41 |
| 10 | 50 |
| 11 | 60 |
```

So, b can be computed from a
`T(a) - (a - 5)` where `T(a)` is the triangular number of `a`

Now, what i need is a way to get to these a,b pairs through a target index.
For example, index 6 points to 'c'
```
abcdeacb -> {6, 2}
      ^
```

I know we can reverse the triangular number formula but i need to pull in the offsets and derive my
own formula based around the triangular number.

So....
```
T(a) is the nth triangular number. Starting with gauss's formula: T(a) = a(a+1)/2

    a(a+1)           a(a+1)-2a       a(a-1)
b = ------ - a + 5 = --------- + 5 = ------ + 5
      2                  2             2

        a(a-1)
b - 5 = ------ -> 2(b-5) = a(a-1) -> 2b - 10 = a**2 - a -> a**2 - a - 2b + 10 = 0
          2

Hey, look! A polynomial!

a**2 - a - 2b + 10 = 0

Use the quadratic formula with a = 1, b = -1, c = -2b+10

    -(-1)+/-Sqrt[(-1)**2-4(1)(-2b + 10)]    1+/-Sqrt(1+8b-40)    1+/-Sqrt(8b-39)
a = ------------------------------------ = ------------------ = ----------------
                  2(1)                             2                    2

We only need the positive root here (i think, im going to go with it)
                  1+Sqrt[8b - 39]
W(b) = a = floor[ --------------- ]
                        2

W(b) is basically the triangular index adjusted for the leading seed length,
in the test data's case, 5. But now we can use this to get the char at any index

But, since 5 is a parameter, not a constant, i need to work back to a form i can pass L in with:

                1 + Sqrt(1+8(b-L)
W(b,L) = floor[ ----------------- ]
                       2
```

Now i just need a function that handles the index reversals to recursivly work backwards to the base
case if `'c' < len(seed)`, at which point, `seed[c]` is returned
