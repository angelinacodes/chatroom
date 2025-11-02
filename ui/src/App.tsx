import * as React from "react";
import "./App.css";

function App() {
  const [ws, setWs] = React.useState<WebSocket | null>(null);
  const [messages, setMessages] = React.useState<string[]>([]);
  const [input, setInput] = React.useState<string>("");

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
    ws?.send(input);
    setInput("");
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleSendMessage();
    }
  };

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
