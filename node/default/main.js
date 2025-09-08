const express = require('express');
const app = express();
const port = 8080;

// Define a route that uses setTimeout to delay the response
app.get('/', (req, res) => {
    console.log('Received request for Hello World.');
    const delayInMilliseconds = 5000; // 5 seconds

    setTimeout(() => {
        res.send('Hello World!');
        console.log('Sent Hello World response after delay.');
    }, delayInMilliseconds);
});

// Start the server
app.listen(port, () => {
    console.log(`Express app listening at http://localhost:${port}`);
});