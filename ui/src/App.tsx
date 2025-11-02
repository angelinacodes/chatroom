import * as React from "react";
import "./App.css";

function App() {
  const [ws, setWs] = React.useState<WebSocket | null>(null);
  const [messages, setMessages] = React.useState<string[]>([]);
  const [input, setInput] = React.useState<string>("");
  const [username, setUsername] = React.useState<string | null>(null);
  const [isRegistered, setIsRegistered] = React.useState<boolean>(false);
  const [error, setError] = React.useState<string>("");

  React.useEffect(() => {
    const socket = new WebSocket("ws://localhost:8080/ws");

    socket.onopen = () => console.log("ws connected");
    socket.onerror = (error) => console.log("ws error", error);
    socket.onclose = () => console.log("disconnected");

    socket.onmessage = (event) => {
      setMessages((prev: string[]) => [...prev, event.data]);
    };

    setWs(socket);

    //unmount
    return () => socket.close();
  }, []);

  const handleSendMessage = () => {
    console.log(ws, "....");
    ws?.send(`${username}: ${input}`); // NOTE: bad hack but works for now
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
      const parsedResult = await result.json();
      setIsRegistered(true);
    } catch (error) {
      console.error("error saving name", error);
      setError("error saving name");
    }
  };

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
            // handleKeyDown={handleSubmitUsername}
          />
          <button onClick={handleSaveUsername}>submit</button>
        </label>

        {error && <p>{error}</p>}
      </div>
    );
  }

  return (
    <>
      {messages.map((item: any, index: number) => (
        <div key={index}>{item}</div>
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
    </>
  );
}

export default App;
