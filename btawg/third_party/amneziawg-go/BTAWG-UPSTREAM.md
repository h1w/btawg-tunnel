This source is AmneziaWG Go v3.1.20261116 from the pinned module in
btawg/go.sum. The unmodified import is recorded in Git commit
dc54a4adf9ccab59c233a294541352a87e1dc903. Its module checksum is
h1:/LZYudfChLgd1qmfKR9gaNg1z4xBW9hyS+Ij0MJNVzo=.

The local changes carry opaque tags between an optional TUN reader
and an optional Bind sender. The tags remain inside the process.
Wire encoding, header protection and padding use the original code.
