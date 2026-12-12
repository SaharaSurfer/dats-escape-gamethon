# first crossing of each threshold per life: state at crossing -> outcome
function tb(t){ if(t<150)return "t000-149"; if(t<300)return "t150-299"; if(t<450)return "t300-449"; if(t<600)return "t450-599"; return "t600+" }
function hb(h){ if(h<=50)return "hp<=50"; if(h<=99)return "hp51-99"; return "hp100" }
function cb(c){ if(c==0)return "ch0"; if(c==1)return "ch1"; return "ch2+" }
function sb(s){ if(s<=2)return "sq1-2"; if(s<=4)return "sq3-4"; return "sq5-7" }
NR==1{for(i=1;i<=NF;i++)h[$i]=i; split("300 205 100 30",TH," "); print "thr\tround\ttrip\tmouse\tturn\thp\tcheese\tcoins\tboots\tbelt\tarmor\tcap\tsquad\tendCause\tevac\tcoinsDeliv\tfutMin\tendTurn"; next}
{
  key=$h["round"]"/"$h["trip"]"/"$h["mouse"]; d=$h["dist"]
  for(i=1;i<=4;i++){ th=TH[i]; if(d<=th && !(key"|"th in done)){ done[key"|"th]=1
     printf "%d\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%d\n", th,$h["round"],$h["trip"],$h["mouse"],$h["turn"],$h["hp"],$h["cheese"],$h["coins"],$h["boots"],$h["belt"],$h["armor"],$h["cap"],$h["squad"],$h["endCause"],$h["evac"],$h["coinsDeliv"],$h["futMin"],$h["endTurn"] } }
}
