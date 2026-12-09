class Solution {
    public int search(int[] nums, int target) {
        int n = nums.length ;

        return helper(nums, target, 0, n-1) ;
    }

    int helper(int[] arr, int target, int s, int e){
        if(s > e){
            return -1;
        }

        int mid = s + (e-s)/2 ;

        if(arr[mid] == target){
            return mid;
        }else if(arr[mid] > target){
            return helper(arr, target, s, mid-1) ;
        }else{
            return helper(arr, target, mid+1, e) ;
        }
    }
}
