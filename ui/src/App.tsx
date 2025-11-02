import * as React from "react";
import "./App.css";

function App() {
  const [todos, setTodos] = React.useState([]);
  const [newItem, setNewItem] = React.useState("");

  const handleFetchTodos = async () => {
    const result = await fetch("http://localhost:8080/todos");
    const parsedResult = await result.json();
    setTodos(parsedResult);
  };

  React.useEffect(() => {
    handleFetchTodos();
  }, []);

  const handleAddTodo = async () => {
    const result = await fetch("http://localhost:8080/todos/add", {
      method: "POST",
      body: JSON.stringify({
        value: newItem,
      }),
    });
    const parsedResult = await result.json();
    setTodos(parsedResult);
    setNewItem("");
  };
  console.log(todos);

  return (
    <>
      <label>
        {`Add new todo item: `}
        <input
          type="text"
          value={newItem}
          onChange={(e) => setNewItem(e.target.value)}
        />
        <button onClick={handleAddTodo}>add</button>
      </label>
      {todos.map((item) => (
        <div>{item.Title}</div>
      ))}
    </>
  );
}

export default App;
