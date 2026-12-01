import { useContext } from "react";
import { UserContext } from "./UserContext";

const UserProfile = () => {
  const { user } = useContext(UserContext);
  return (
    <div>
      {console.log(user)}
      Dashboard
      <div>
        <h2>Welcome, {user.name}</h2>
        <p>{user.role}</p>
      </div>
    </div>
  );
};

export default UserProfile;
