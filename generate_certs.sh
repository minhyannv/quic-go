#!/bin/bash
set -e

OUT=certs
mkdir -p $OUT

echo "Generating CA key and certificate"
openssl req -x509 -sha256 -nodes -days 3650 -newkey rsa:2048 \
  -keyout $OUT/ca.key \
  -out    $OUT/ca.crt \
  -subj "/O=quic Certificate Authority/" \
  -addext "keyUsage=keyCertSign, cRLSign"

echo "Generating server key and CSR"
openssl req -new -nodes -newkey rsa:2048 \
  -keyout $OUT/server.key \
  -out    $OUT/server.csr \
  -subj "/O=quic/"

echo "Signing server certificate"
openssl x509 -req -sha256 -days 3650 \
  -in  $OUT/server.csr \
  -out $OUT/server.crt \
  -CA  $OUT/ca.crt \
  -CAkey $OUT/ca.key \
  -CAcreateserial \
  -extfile <(cat <<EOF
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = DNS:localhost,IP:127.0.0.1
EOF
)

openssl x509 -noout -text -in $OUT/server.crt


# 如果需要客户端证书
echo "Generating client key and CSR"
openssl req -new -nodes -newkey rsa:2048 \
  -keyout $OUT/client.key \
  -out    $OUT/client.csr \
  -subj "/O=quic/CN=client"

echo "Signing client certificate"
openssl x509 -req -sha256 -days 3650 \
  -in  $OUT/client.csr \
  -out $OUT/client.crt \
  -CA  $OUT/ca.crt \
  -CAkey $OUT/ca.key \
  -CAserial $OUT/ca.srl \
  -extfile <(cat <<EOF
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = clientAuth
EOF
)

openssl x509 -noout -text -in $OUT/client.crt