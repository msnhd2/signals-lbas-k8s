const express = require('express');
const app = express();
const port = 8080;

let server;

// Define uma rota que usa setTimeout para atrasar a resposta, simulando um processamento assíncrono
app.get('/', (req, res) => {
    console.log('Received request for Hello World.');
    const delayInMilliseconds = 5000; // 5 seconds

    setTimeout(() => {
        res.send('Hello World!');
        console.log('Sent Hello World response after delay.');
    }, delayInMilliseconds);
});

// Inicia o servidor
server = app.listen(port, () => {
    console.log(`Express app listening at http://localhost:${port}`);
});

// Encerramento gracioso ao receber SIGTERM
process.on('SIGTERM', () => {
    console.log('SIGTERM received. Shutting down gracefully...');
    
    // Para de aceitar novas requisições
    server.close(() => {
        console.log('All connections closed. Server shut down.');
        process.exit(0); // Exit no processo
    });

    // Força desligamento se as conexões não forem fechadas dentro de um tempo limite
    setTimeout(() => {
        console.error('Forcing shutdown due to timeout.');
        process.exit(1); // Exit com erro
    }, 10000); // 10 segundos timeout
});