
文件大小

ll -alh
du -s *
cat *
awk

网络\进程
lsof -i :80 :80-100 tcp:80 @127.0.0.1
lsof -p 123

ss -tnp
iftop -pN
htop
ps aux --sort=-%cpu | head -10


netstat -rn

