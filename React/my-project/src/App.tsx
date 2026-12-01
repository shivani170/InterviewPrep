import { useState } from 'react'
import './App.css'
import { UserContext } from './Context/UserContext'
import Dashboard from './Context/Dashboard'
import UserProfile from './Context/UserProfile'

function App() {
  const [user, setUser] = useState({
    name: "Shivani",
    role: "FE"
  })

  return (
    <>
      <section id="center">
       <UserContext.Provider value={{user, setUser}} >
        <Dashboard />
        <UserProfile />
       </UserContext.Provider>
      </section>


    </>
  )
}

export default App
