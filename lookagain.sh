find . -type f -name "*.sh" | sort -r | while read -r file; do 
echo "< $file"
done 