#!/usr/bin/env bash
# agg.sh <column-expr awk> <label> : aggregate engagements.tsv by an awk key expression
awk -F'\t' "NR>1{k=$1; n[k]++; d[k]+=\$15; t[k]+=\$16; K[k]+=\$17; D[k]+=\$18; if(\$17>\$18) w[k]++; if(\$17<\$18) l[k]++} END{printf \"%-16s %5s %6s %6s %5s %5s %5s %5s %5s\n\",\"$2\",\"eng\",\"dealt\",\"taken\",\"kills\",\"death\",\"K/D\",\"win\",\"loss\"; for(x in n) printf \"%-16s %5d %6d %6d %5d %5d %5.2f %5d %5d\n\", x,n[x],d[x],t[x],K[x],D[x],(D[x]?K[x]/D[x]:99),w[x],l[x]}" engagements.tsv | sort
