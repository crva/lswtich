import { useState } from "react";
import logo from "./assets/images/logo-universal.png";
import "./App.css";
import { Greet, StartV1 } from "../wailsjs/go/main/App";

function App() {
  const [resultText, setResultText] = useState(
    "Please enter your name below 👇",
  );
  const [name, setName] = useState("");
  const updateName = (e: any) => setName(e.target.value);
  const updateResultText = (result: string) => setResultText(result);

  function greet() {
    Greet(name).then(updateResultText);
  }

  function startV1() {
    const opts = {
      gridSize: 30,
      betweenClickMs: 1500,
      click1: "25,3",
      click2: "21,12",
      loginUserCell: "2,10",
      loginPassCell: "2,12",
      loginButtonCell: "4,25",
      iconOffsetXPerc: 0.92,
      iconOffsetYPerc: 0.06,
      signOutOffsetXPerc: 0.92,
      signOutOffsetYPerc: 0.18,
    } as any;
    StartV1(opts)
      .then(updateResultText)
      .catch((e: any) => updateResultText(String(e)));
  }

  return (
    <div id="App">
      <img src={logo} id="logo" alt="logo" />
      <div id="result" className="result">
        {resultText}
      </div>
      <div id="input" className="input-box">
        <input
          id="name"
          className="input"
          onChange={updateName}
          autoComplete="off"
          name="input"
          type="text"
        />
        <button className="btn" onClick={greet}>
          Greet
        </button>
        <button className="btn" style={{ marginLeft: 8 }} onClick={startV1}>
          Run v1
        </button>
      </div>
    </div>
  );
}

export default App;
