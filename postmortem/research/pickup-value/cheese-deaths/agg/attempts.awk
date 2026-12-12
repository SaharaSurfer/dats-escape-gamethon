# usage: awk -v thr=50 -v def=any -f attempts.awk trans.tsv
# columns: 1 round 2 trip 3 mouse 4 life 5 turn 6 hp 7 cheese 12 outcome 13 planner 14 streak 15 mstreak 20 allWalk 21 nTrav 22 band 23 hasNote
function head(   p,s){p=($13=="true"); s=$14+0
  if(def=="plan") return p; if(def=="k2") return s>=2; if(def=="k3") return s>=3; if(def=="any") return p||s>=2; if(def=="m2") return $15>=2; return 0}
function closeAtt(){ if(!inAtt) return; att++; o=lastOut; w=!moved?"nomove":(attWalk?"walked":"new");
  if(o=="picked") {ar[w]++} else if(o ~ /^dead/){ad[w]++; adc[w" "substr(o,6)]++} else {aa[w]++}; an[w]++; inAtt=0 }
function closeSpell(){ if(!inSp) return; sp++;
  if(lastOut=="picked") spR++; else if(lastOut ~ /^dead/){ if(lastHead) spDH++; else if(tried) spDT++; else spDN++} else { if(tried) spOT++; else spON++ }
  inSp=0; closeAtt() }
NR==1{next}
{ key=$1" "$2" "$3" "$4; hurt=($6<=thr && $7==0)
  if(key!=pk || $5!=pt+1 || !hurt){ closeSpell() }
  pk=key; pt=$5
  if(!hurt){ next }
  if(!inSp){inSp=1; tried=0}
  h=head()
  if(h){ tried=1; if(!inAtt){inAtt=1; attWalk=1; moved=0}; if($21>0){moved=1; if($20!="true") attWalk=0} } else { if(inAtt) {closeAtt()} }
  if($12=="picked") tried=1
  if($12=="picked" && !h) quick++
  lastOut=$12; lastHead=h
  if($12!="alive"){ if(inAtt) closeAtt(); closeSpell() }
}
END{ closeSpell()
  printf "thr=%d def=%s spells=%d reached=%d died_heading=%d died_tried_earlier=%d died_never_tried=%d other_tried=%d other_never=%d pickups_not_flagged=%d\n", thr,def,sp,spR,spDH,spDT,spDN,spOT,spON,quick
  for(w in an) printf "  attempts route=%s n=%d reached=%d died=%d abandoned=%d death_rate=%.3f (hatch %d ball %d hit %d)\n", w, an[w], ar[w], ad[w], aa[w], ad[w]/an[w], adc[w" hatch"], adc[w" ball"], adc[w" hit"] }
