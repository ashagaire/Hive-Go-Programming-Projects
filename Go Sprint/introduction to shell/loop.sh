count=$1
limit=$((count > 100 ? 100: count))
for (( i = 1; i <= limit; i++ )) do
    echo "This is loop number $i"
done