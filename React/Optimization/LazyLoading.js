
import { lazy, Suspense } from "react";

const AuditLogs = lazy(() => import("./AuditLogs"));
const YamlEditor = lazy(() => import("./YamlEditor"));
const MonitoringCharts = lazy(
  () => import("./MonitoringCharts")
);

function App() {
  const [activeTab, setActiveTab] = useState("overview");

  return (
    <div>
      <nav>
        <button onClick={() => setActiveTab("overview")}>
          Overview
        </button>
        <button onClick={() => setActiveTab("audit")}>
          Audit Logs
        </button>
        <button onClick={() => setActiveTab("yaml")}>
          YAML Editor
        </button>
      </nav>

      <Suspense fallback={<div>Loading feature...</div>}>
        {activeTab === "audit" && <AuditLogs />}
        {activeTab === "yaml" && <YamlEditor />}
        {activeTab === "monitoring" && <MonitoringCharts />}
        {activeTab === "overview" && <div>Overview</div>}
      </Suspense>
    </div>
  );
}
