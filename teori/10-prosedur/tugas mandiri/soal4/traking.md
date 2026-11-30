a. in p, q : integer 
procedure procX(in p, q : integer)
algoritma
    p <- p * 2
    q <- p + q
endprocedure

program tracing3
kamus
    m : integer
algoritma
    m <- 5
    procX(m, m)
    output(m)
endprogram 

Output baris 13: 5

b. in p : integer, in/out q : integer 
procedure procX(in p : integer, in/out q : integer)
algoritma
    p <- p * 2
    q <- p + q
endprocedure

program tracing3
kamus
    m : integer
algoritma
    m <- 5
    procX(m, m)
    output(m)
endprogram

Output baris 13: 15

c. in/out p : integer, in q : integer 
procedure procX(in/out p : integer, in q : integer)
algoritma
    p <- p * 2
    q <- p + q
endprocedure

program tracing3
kamus
    m : integer
algoritma
    m <- 5
    procX(m, m)
    output(m)
endprogram

Output baris 13: 10

d. in/out p, q : integer 
procedure procX(in/out p, q : integer)
algoritma
    p <- p * 2
    q <- p + q
endprocedure

program tracing3
kamus
    m : integer
algoritma
    m <- 5
    procX(m, m)
    output(m)
endprogram

Output baris 13: 20