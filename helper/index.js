const express = require('express')

const app = express()
const port = 8000
app.use(express.json());
app.use(express.urlencoded({extended:true}))

app.get('/',(req,res)=> {
        res.status(200).send("welcome to learncodeonline server")
    })

app.get('/get',(req,res)=>{
    res.status(200).json({message : "hello from learncodeonline"})

})

app.post('/post',(req,res)=>{
    let myjson = req.body
    res.status(200).send(myjson)
})

app.post('/postform',(req,res)=>{
    res.status(200).send(JSON.stringify(req.body));
})

app.listen(port,()=>{
    console.log(`app is listening on port number : ${port} 🔥`)
})