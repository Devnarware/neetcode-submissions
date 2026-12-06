class Solution {
    public boolean isPalindrome(String a) {
        int i = 0;
        int j = a.length() - 1 ;

        a = a.toLowerCase() ;

        while(i <= j){
            while(i < j && !isAlphaNum(a.charAt(i))) {
                i++; 
                continue ;
            }

            while(i < j && !isAlphaNum(a.charAt(j))){
                j--; 
                continue ;
            }

            if(a.charAt(i) != a.charAt(j)){
                return false ;
            }

            i++;
            j-- ;
        }

        return true;
    }

    public boolean isAlphaNum(char c){
        if (
            c >= 'A' && c <= 'Z' ||
            c >= 'a' && c <= 'z' || 
            c >= '0' && c <= '9'
        ) return true;

        return false ;
    }
}
