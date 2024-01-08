# FILECOUNT=$(find $LOCATION -type f | wc -l)
# DIRCOUNT=$(find $LOCATION -type d | wc -l)
find . -mindepth 1 -type f,d | wc -l
