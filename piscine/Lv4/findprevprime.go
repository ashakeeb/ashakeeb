package piscine
import(
   
)

func FindPrevPrime(nbr int)int{
    for j := nbr; j >=2; j--{
        if Isprime(j) {
            return (j)
        }
    }
    return 0
}

func Isprime(n int)bool{
    if n < 2 {
        return false
    }
    for i := 2; i < n; i++ {
       if n % i == 0 {
            return false
        }
    }
    return true
}