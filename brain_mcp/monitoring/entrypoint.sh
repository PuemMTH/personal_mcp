#!/bin/sh
set -e

# Replace ${API_URL} in nginx template → /etc/nginx/conf.d/default.conf
# Only substitute $API_URL so nginx's own $variables are left intact.
envsubst '${API_URL}' \
  < /etc/nginx/conf.d/default.conf.template \
  > /etc/nginx/conf.d/default.conf

exec nginx -g 'daemon off;'
