package main

import (
"fmt"
)
func main (){
na := "Sasha sloan"

fmt.Println(rot14(na))
}
func rot14(na string)string{
for _,r := range na {
if r >= 'a' && r <= 'z'{
    na = ((r-'a')+14)+'a'
  }else if   r >= 'A' && r <= 'Z'{
     na = ((na -'A')+14)+'A'
   }else{
    return string
   }
  }
result += string (na)
 }
return result
}
