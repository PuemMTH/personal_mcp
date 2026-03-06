FROM nginx:1.27-alpine

# Remove default config
RUN rm /etc/nginx/conf.d/default.conf

# Copy nginx template and static files
COPY nginx.conf.template /etc/nginx/conf.d/default.conf.template
COPY index.html /usr/share/nginx/html/index.html

# Copy and enable custom entrypoint
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 80

ENTRYPOINT ["/entrypoint.sh"]
