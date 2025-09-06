async function getData(){
    let data = await fetch("http://127.0.0.1:5000/users", {
        method: "POST",
        headers: {
            'Content-Type': 'application/json',
            'Access-Control-Allow-Origin': '*',
        },
        body: JSON.stringify({id: +(document.getElementById("uId").value), name: ""})
    }).then(response =>{
        if (response.ok) {
            return response.json()
        }
        else {
            document.getElementById("data").innerHTML = "Error: " + response.statusText
        }
    })
    document.getElementById("data").innerHTML = data.name
    console.log(document.cookie)
}