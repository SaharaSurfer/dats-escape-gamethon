# usage: awk -F'\t' -v G=<grouping> -f tables.awk ../out/mt.tsv
# grouping: band_turn | band_hp | band_squad | band_cheese | iring_turn_hp | iring_cheese
function band(d){ if(d<=30)return "a<=30"; if(d<=100)return "b30-100"; if(d<=205)return "c100-205"; if(d<=300)return "d205-300"; if(d<=391)return "e300-391"; return "f>391" }
function tb(t){ if(t<150)return "t000-149"; if(t<300)return "t150-299"; if(t<450)return "t300-449"; if(t<600)return "t450-599"; return "t600+" }
function hb(h){ if(h<=50)return "hp<=50"; if(h<=75)return "hp51-75"; if(h<=99)return "hp76-99"; return "hp100" }
function sb(s){ if(s<=2)return "sq1-2"; if(s<=4)return "sq3-4"; return "sq5-7" }
function cb(c){ if(c==0)return "ch0"; if(c==1)return "ch1"; return "ch2+" }
NR==1{for(i=1;i<=NF;i++)h[$i]=i; next}
{
  d=$h["dist"]; t=$h["turn"]; hp=$h["hp"]; sq=$h["squad"]; ch=$h["cheese"]
  if(G=="band_turn") k=band(d)"\t"tb(t)
  else if(G=="band_hp") { if(t>=450) next; k=band(d)"\t"hb(hp) }
  else if(G=="band_squad") { if(t>=450) next; k=band(d)"\t"sb(sq) }
  else if(G=="band_cheese") { if(t>=450) next; k=band(d)"\t"cb(ch) }
  else if(G=="iring_turn_hp") { if(d>205) next; k=tb(t)"\t"hb(hp) }
  else if(G=="iring_cheese") { if(d>205) next; k=tb(t)"\t"cb(ch) }
  else if(G=="band_coins") { if(t>=450) next; c=$h["coins"]; k=band(d)"\t"(c==0?"co0":(c<=2?"co1-2":(c<=4?"co3-4":"co5+"))) }
  n[k]++; life[k"|"$h["round"]"/"$h["trip"]"/"$h["mouse"]]=k
  ri[k]+=$h["reachIring"]; ev[k]+=$h["evac"]; cd[k]+=$h["coinsDeliv"]; s100[k]+=$h["surv100"]; s200[k]+=$h["surv200"]
  hs[k]+=$h["evHatch"]+$h["evBall"]+$h["evHit"]
}
END{
  for(x in life) nl[life[x]]++
  printf "group\tmouseTurns\tlives\tP(reachIring)\tP(evac)\tE[coinsDeliv]\tP(surv100)\tP(surv200)\tdmgEvents/100turns\n"
  PROCINFO["sorted_in"]="@ind_str_asc"
  for(k in n) printf "%s\t%d\t%d\t%.3f\t%.4f\t%.3f\t%.3f\t%.3f\t%.2f\n", k, n[k], nl[k], ri[k]/n[k], ev[k]/n[k], cd[k]/n[k], s100[k]/n[k], s200[k]/n[k], 100*hs[k]/n[k]
}
