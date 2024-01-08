# FILECOUNT=$(find $LOCATION -type f | wc -l)
# DIRCOUNT=$(find $LOCATION -type d | wc -l)
find . -not -path '*/.*'| wc -l
