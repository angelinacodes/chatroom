import * as React from "react";
import "./App.css";

type Message = { message: string; username: string; channel: string };

const channels = [
  //just hardcode for now
  "general",
  "engineering",
  "social",
];

function App() {
  const [ws, setWs] = React.useState<WebSocket | null>(null);
  const [messages, setMessages] = React.useState<Message[]>([]);
  const [input, setInput] = React.useState<string>("");
  const [username, setUsername] = React.useState<string | null>(null);
  const [isRegistered, setIsRegistered] = React.useState<boolean>(false);
  const [error, setError] = React.useState<string>("");
  const [selectedChannel, setSelectedChannel] =
    React.useState<string>("general"); // bad type

  React.useEffect(() => {
    const socket = new WebSocket("ws://localhost:8080/ws");

    socket.onopen = () => console.log("ws connected");
    socket.onerror = (error) => console.log("ws error", error);
    socket.onclose = () => console.log("disconnected");

    socket.onmessage = (event) => {
      console.log("EVENT", event.data, JSON.parse(event.data));

      setMessages((prev: Message[]) => [...prev, JSON.parse(event.data)]);
    };

    setWs(socket);

    //unmount
    return () => socket.close();
  }, []);

  const handleSendMessage = () => {
    const obj = {
      message: input,
      username: username,
      channel: selectedChannel,
    };
    const blob = new Blob([JSON.stringify(obj, null, 2)], {
      type: "application/json",
    });
    ws?.send(blob);
    setInput("");
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleSendMessage();
    }
  };

  const handleSaveUsername = async () => {
    try {
      const result = await fetch("http://localhost:8080/user/new", {
        method: "POST",
        body: JSON.stringify({ name: username }),
      });
      await result.json();
      setIsRegistered(true);
    } catch (error) {
      console.error("error saving name", error);
      setError("error saving name");
    }
  };

  const filteredMessages = messages.filter(
    ({ channel }) => channel === selectedChannel
  );

  if (!isRegistered) {
    return (
      <div>
        <h1>Join the chat:</h1>
        <label>
          {`User name: `}
          <input
            type="text"
            value={username ?? ""}
            onChange={(e) => setUsername(e.target.value)}
          />
          <button onClick={handleSaveUsername}>submit</button>
        </label>

        {error && <p>{error}</p>}
      </div>
    );
  }

  return (
    <>
      {filteredMessages.map((item: any, index: number) => (
        <div key={index}>{`${item.username}: ${item.message}`}</div>
      ))}
      <label>
        {`message: `}
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
        />
        <button onClick={handleSendMessage}>send</button>
      </label>

      <div>
        {channels.map((channel) => (
          <button
            style={{
              textDecoration:
                channel === selectedChannel ? "underline" : "none",
            }}
            onClick={() => setSelectedChannel(channel)}
          >
            {channel}
          </button>
        ))}
      </div>
    </>
  );
}

export default App;
