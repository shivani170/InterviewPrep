useState:
It is a state used in functional component to store the data & re-render the state when the state changes.

function counter() {

const [count, setState] = useState(0)
 <!-- store state and schedule state when changes  -->

const increment = (prevState) => prevState + 1

render {
    <div>
    {count}
    <button onClick={increment}>+</button>
    </div>
}
}

UseEffect: Used to fetch the data & the loading state & the error state, when component mounts
