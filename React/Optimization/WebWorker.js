
function AuditDashboard({ logs }) {
  const [summary, setSummary] = useState(null);
  const workerRef = useRef(null);

  useEffect(() => {
    const worker = new Worker(
      new URL("./audit.worker.js", import.meta.url),
      { type: "module" }
    );

    workerRef.current = worker;

    worker.onmessage = event => {
      setSummary(event.data);
    };

    return () => {
      worker.terminate();
      workerRef.current = null;
    };
  }, []);

  function analyzeLogs() {
    workerRef.current?.postMessage({
      type: "ANALYZE",
      logs
    });
  }

  return (
    <>
      <button onClick={analyzeLogs}>
        Analyze audit logs
      </button>

      {summary && <pre>{JSON.stringify(summary, null, 2)}</pre>}
    </>
  );
}
