fn main() {
    let input = [
        "52500467-52574194","655624494-655688785","551225-576932","8418349387-8418411293","678-1464","33-79","74691-118637","8787869169-8787890635","9898977468-9899009083","548472423-548598890","337245835-337375280","482823-543075","926266-991539","1642682920-1642753675","3834997-3940764","1519-2653","39697698-39890329","3-21","3251796-3429874","3467-9298","26220798-26290827","80-124","200638-280634","666386-710754","21329-64315","250-528","9202893-9264498","819775-903385","292490-356024","22-32","2663033-2791382","133-239","56514707-56704320","432810-458773","4949427889-4949576808"
    ];

    let output1 = part1(input);
    println!("part1 output {output1}");
    let output2 = part2(input);
    println!("part2 output {output2}");
}

fn part1(input: [&str; 35]) -> u64
{
    let mut output: u64 = 0;
    for s in input
    {
        let pos = s.find('-').unwrap();
        let s1: u64 = (&s[0..pos]).parse().unwrap();
        let s2: u64 = (&s[pos+1..s.len()]).parse().unwrap();

        for i in s1..=s2
        {
            let si = i.to_string();
            if si[0..si.len()/2] == si[si.len()/2..si.len()]
            {
                output += i;
            }
        }
    }
    return output;
}

fn part2(input: [&str; 35]) -> u64
{
    let mut output: u64 = 0;
    for s in input
    {
        let pos = s.find('-').unwrap();
        let s1: u64 = (&s[0..pos]).parse().unwrap();
        let s2: u64 = (&s[pos+1..s.len()]).parse().unwrap();

        for i in s1..=s2
        {
            let si = i.to_string();
            // the lion does not concern himself with sub-optimal asymptotic complexity
            for j in 0..si.len()/2
            {
                let pattern = &si[0..j+1];
                let temp = si.replace(pattern, "");
                if temp == ""
                {
                    output += i;
                    break;
                }
            }
        }
    }
    return output;
}
