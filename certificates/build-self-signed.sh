openssl req -x509 -newkey rsa:2048 -sha256 -days 365 \
  -nodes \
  -keyout ./localhost.key \
  -out ./localhost.crt \
  -config ./localhost.cnf