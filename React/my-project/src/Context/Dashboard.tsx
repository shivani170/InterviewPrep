import { useContext } from "react";
import { UserContext } from "./UserContext";

const Dashboard = () => {
  const { user } = useContext(UserContext);
  return (
    <div>
      Dashboard
      <div>
        <h2>Welcome, {user.name}</h2>
        <p>{user.role}</p>
      </div>
    </div>
  );
};

export default Dashboard;
