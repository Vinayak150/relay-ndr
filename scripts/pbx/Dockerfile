FROM alpine:3.22
RUN apk add --no-cache asterisk && mkdir -p /proof /clips /var/spool/asterisk/outgoing /run/asterisk && chown asterisk:asterisk /proof /clips /var/spool/asterisk/outgoing /run/asterisk && printf '[modules]\nautoload=yes\n' >/etc/asterisk/modules.conf
COPY --chown=asterisk:asterisk extensions.conf pjsip.conf /etc/asterisk/
RUN printf '[options]\nentityid=02:00:00:00:00:11\n' >/etc/asterisk/asterisk.conf && touch /etc/asterisk/pjproject.conf /etc/asterisk/rtp.conf /etc/asterisk/logger.conf
USER asterisk
CMD ["asterisk","-f","-vvvv"]
