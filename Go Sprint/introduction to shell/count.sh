files=`find . | wc -l`
multiply=$((files * 5))
printf "\t\vTotal files * 5: %d\v\n"  "$multiply"
