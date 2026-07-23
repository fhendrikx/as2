
Welcome to AS2

```
_____/\\\\\\\\\________/\\\\\\\\\\\______/\\\\\\\\\_____\
 ___/\\\\\\\\\\\\\____/\\\/////////\\\__/\\\///////\\\___\
  __/\\\/////////\\\__\//\\\______\///__\///______\//\\\__\
   _\/\\\_______\/\\\___\////\\\___________________/\\\/___\
    _\/\\\\\\\\\\\\\\\______\////\\\_____________/\\\//_____\
     _\/\\\/////////\\\_________\////\\\_______/\\\//________\
      _\/\\\_______\/\\\__/\\\______\//\\\____/\\\/___________\
       _\/\\\_______\/\\\_\///\\\\\\\\\\\/____/\\\\\\\\\\\\\\\_\
        _\///________\///____\///////////_____\///////////////__
```

An assembler for a hypothetical 8-bit instruction set.

Please see [instruction set](8bit.txt) for more information about the instruction set.


# Building

You will need to install Go.

To build, simply invoke:

    go mod tidy
    go build .


# Running

To compile a file called test.S, simply invole:

    as2 test.S

This will compile into a file called test.bin.

If you want to see the listing details, include the flag -l.

