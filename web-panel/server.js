const express = require('express');
const bodyParser = require('body-parser');
const bcrypt = require('bcryptjs');
const fs = require('fs');
const path = require('path');
const app = express();
const port = 3000;

// Middleware
app.use(bodyParser.urlencoded({ extended: true }));
app.use(express.static('public')); // Serve static files from 'public' directory

// Utility function to read users from users.json
function getUsers() {
    const filePath = path.join(__dirname, 'users.json');
    if (fs.existsSync(filePath)) {
        return JSON.parse(fs.readFileSync(filePath, 'utf8'));
    }
    return [];
}

// Handle login requests
app.post('/login', (req, res) => {
    const { name, password } = req.body;
    const users = getUsers();
    const user = users.find(u => u.username === name);

    if (user && bcrypt.compareSync(password, user.password)) {
        res.send('Login successful');
    } else {
        res.send('Invalid username or password');
    }
});

// Handle password reset requests
app.post('/reset-password', (req, res) => {
    const { email } = req.body;
    // Example: Send a password reset link or token to the provided email
    // This is just a placeholder
    res.send('Password reset link sent to ' + email);
});

// Start the server
app.listen(port, () => {
    console.log(`Server running at http://localhost:${port}`);
});
