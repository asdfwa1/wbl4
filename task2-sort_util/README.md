go build -o mysort .
./mysort -mode=server -addr=:8001 -self=localhost:8001 &
./mysort -mode=server -addr=:8002 -self=localhost:8002 &
./mysort -mode=server -addr=:8003 -self=localhost:8003 &

linux /usr/bin/time -v  sort -k 2 -M -r -t "," < testMonth.txt
/usr/bin/time -v ./mysort -k 2 -M -r -d "," -peers="localhost:8001,localhost:8002,localhost:8003" < testMonth.txt
windows time ./mysort -k 1 -M -r -d "," -peers="localhost:8001,localhost:8002,localhost:8003" < testMonth.txt 
