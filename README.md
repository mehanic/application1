# application1
chat-server

This Go program is an implementation of a simple multi-user chat server with support for:
connecting multiple clients via TCP,
changing nicknames,
sending private messages,
public messages (with the public message text encrypted using ROT13),
logging all events to a file.
What the server can do:
If you connect via telnet localhost 8080, you can:
write in the chat, and all clients will receive the message (but in ROT13),
change your nickname using /nick Name,
send a private message using /msg Name text,
see notifications about other users connecting/disconnecting.