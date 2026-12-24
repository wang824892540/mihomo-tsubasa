import socket as s,struct as st
with s.create_connection(('127.0.0.1',17891),5) as c,s.socket(s.AF_INET,s.SOCK_DGRAM) as u:
 u.settimeout(6)
 c.sendall(bytes.fromhex('050100'))
 assert c.recv(2)==bytes.fromhex('0500')
 c.sendall(bytes.fromhex('05030001000000000000'))
 r=c.recv(64)
 assert r[:4]==bytes.fromhex('05000001'),r
 proxy=('127.0.0.1',int.from_bytes(r[8:10],'big'))
 targets={221:'1.1.1.1',222:'8.8.8.8'}
 for i,host in targets.items():
  pkt=st.pack('!HHHHHH',i,256,1,0,0,0)+bytes.fromhex('076578616d706c6503636f6d0000010001')
  u.sendto(bytes.fromhex('00000001')+s.inet_aton(host)+st.pack('!H',53)+pkt,proxy)
 while targets:
  b,a=u.recvfrom(4096)
  host=s.inet_ntoa(b[4:8])
  port,i,flags,q,n=st.unpack('!HHHHH',b[8:18])
  assert a==proxy and targets.pop(i)==host and port==53 and flags&32768 and flags&15==0 and n>0
  print(host,i,n,'OK')
