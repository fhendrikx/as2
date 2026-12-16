
Welcome to AS2

```
_____/\\\\\\\\\________/\\\\\\\\\\\______/\\\\\\\\\_____
 ___/\\\\\\\\\\\\\____/\\\/////////\\\__/\\\///////\\\___
  __/\\\/////////\\\__\//\\\______\///__\///______\//\\\__
   _\/\\\_______\/\\\___\////\\\___________________/\\\/___
    _\/\\\\\\\\\\\\\\\______\////\\\_____________/\\\//_____
     _\/\\\/////////\\\_________\////\\\_______/\\\//________
      _\/\\\_______\/\\\__/\\\______\//\\\____/\\\/___________
       _\/\\\_______\/\\\_\///\\\\\\\\\\\/____/\\\\\\\\\\\\\\\_
        _\///________\///____\///////////_____\///////////////__
```

An assembler for a 16-bit instruction set.

Please see [encoding](enc.txt) for more information about the instruction set.


# Building

You will need to install Go.

To build, simply invoke:

    go mod tidy
    go build .


# Running

To compile a file called test.S, simply invoke:

    as2 test.S

This will compile test.S and generate test.bin

    as2 test.S --lst

This will compile test.S and generate test.bin and test.lst

    as2 test.S --lst --sym

This will compile test.S and generate test.bin, test.lst and test.sym

