# for entry in ./*/
# do
# echo "$entry"
# ls "$entry"/*.jpg -l | wc -l
# done
FILECOUNT=$(find $LOCATION -type f | wc -l)