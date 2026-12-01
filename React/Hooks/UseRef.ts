function Input() {
  const inputRef = useRef(null);

  function focusInput() {
    inputRef.current.focus();
  }

  return (
    <>
      <input ref={inputRef} />
      <button onClick={focusInput}>
        Focus
      </button>
    </>
  );
}

const app = {
  id: "app-101",
  name: "payment-service",
  status: "Running"
};

const updatedApp = { ...app };

console.log(app === updatedApp); // false



