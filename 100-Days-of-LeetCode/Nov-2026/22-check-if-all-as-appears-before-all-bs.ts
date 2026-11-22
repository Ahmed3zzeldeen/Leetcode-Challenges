function checkString(s: string): boolean {
  if (s.length === 1) {
    return true;
  } else {
    for (let i = 0; i < s.length - 1; i++) {
      const currChar = s[i];
      const nextChar = s[i + 1];
      if ((currChar === "b") & (nextChar === "a")) {
        return false;
      }
    }
    return true;
  }
}

console.log("Case 1");
console.log(checkString("aaabbb"));
console.log("Case 2");
console.log(checkString("abab"));
console.log("Case 3");
console.log(checkString("bbb"));
console.log("Case 2");
console.log(checkString("abab"));
