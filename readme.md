1.  conn, err := net.Dial("tcp", bootstrapAddr) like get request connecting to the server
2.  conn.Write([]byte("GET_PEERS")) like res.send
3.  n, err := conn.Read(buffer) like response from get request

