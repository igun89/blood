// Load environment variables in non-production environments
if (process.env.NODE_ENV !== 'production') {
  require('dotenv').config();
}

// Import required modules
const nodemailer = require('nodemailer');
const crypto = require('crypto');
const express = require('express');
const path = require('path');
const fs = require('fs').promises;
const passport = require('passport');
const bcrypt = require('bcrypt');
const flash = require('express-flash');
const session = require('express-session');
const logger = require('morgan');
const mongoose = require('mongoose');
const initializePassport = require('./passport-config');
const User = require('/root/web-panel/users.js'); // Ensure User model is correctly imported

const app = express();

// Connect to MongoDB
mongoose.connect('mongodb://localhost:27017/mydatabase', {
  useNewUrlParser: true,
  useUnifiedTopology: true,
})
.then(() => console.log('MongoDB connected'))
.catch(err => console.error('MongoDB connection error:', err));

// Set up view engine and static files
app.set('views', path.join(__dirname, 'views'));
app.use(express.static(path.join(__dirname, 'public')));
app.set('view engine', 'ejs'); // Set EJS as the view engine

// Middleware
app.use(logger('dev'));
app.use(express.urlencoded({ extended: false }));
app.use(express.json());
app.use(flash());
app.use(session({
  secret: process.env.SESSION_SECRET || 'default_secret',
  resave: false,
  saveUninitialized: false,
  cookie: { maxAge: 1000 * 60 * 60 } // 1 hour
}));
app.use(passport.initialize());
app.use(passport.session());

// Initialize Passport
initializePassport(
  passport,
  async name => await User.findOne({ name }),
  async id => await User.findById(id)
);

// Routes
app.get('/welcome', (req, res) => {
  if (req.isAuthenticated()) {
    return res.redirect('/');
  }
  res.render('welcome.ejs');
});

app.get('/login', checkNotAuthenticated, (req, res) => {
  res.render('login.ejs');
});

app.post('/login', checkNotAuthenticated, passport.authenticate('local', {
  successRedirect: '/',
  failureRedirect: '/login',
  failureFlash: true
}));

app.get('/signup', checkNotAuthenticated, (req, res) => {
  res.render('signup.ejs'); // Ensure this file exists
});

app.post('/signup', async (req, res) => {
  const { username, password } = req.body;

  try {
    // Check how many users currently exist
    const userCount = await User.countDocuments();

    // Limit the number of users to 1
    if (userCount >= 1) {
      req.flash('error', 'User limit reached. Cannot create more accounts.');
      return res.redirect('/signup');
    }

    // Check if username is already taken
    const existingUser = await User.findOne({ name: username });
    if (existingUser) {
      req.flash('error', 'Username already exists');
      return res.redirect('/signup');
    }

    // Hash the password
    const hashedPassword = await bcrypt.hash(password, 10);

    // Create new user
    const newUser = new User({
      name: username,
      password: hashedPassword
    });

    await newUser.save();

    // Redirect to login page or homepage after successful signup
    req.flash('success', 'Sign up successful, please log in');
    res.redirect('/login');
  } catch (err) {
    console.error(err);
    res.status(500).send('Server Error');
  }
});


app.get('/', checkAuthenticated, async (req, res) => {
  try {
    const file = await fs.readFile('data.db', 'utf-8');
    const data = file.split('\n')
                     .filter(line => line.includes("{") || line.includes('"custom":{'))
                     .map(line => JSON.parse(line));

    res.render('index.ejs', { data });
  } catch (err) {
    console.error(err);
    res.status(500).send('Server Error');
  }
});

// Route for Forgot Password
app.get('/forgot-password', (req, res) => {
    res.render('forgot-password'); // Create this view for inputting email
});

// Handle Forgot Password Request
app.post('/forgot-password', async (req, res) => {
    const { email } = req.body;
    const user = await User.findOne({ name: email }); // Adjust based on your field

    if (!user) {
        req.flash('error', 'User not found');
        return res.redirect('/forgot-password');
    }

    const token = crypto.randomBytes(32).toString('hex');
    user.resetToken = token;
    user.resetTokenExpiry = Date.now() + 3600000; // 1 hour expiration
    await user.save();

    // Configure nodemailer with your SMTP service
    const transporter = nodemailer.createTransport({
        host: 'atempramalaga.es', // e.g., smtp.mailgun.org
        port: 587, // Use 465 for secure connections
        secure: false, // true for 465, false for other ports
        auth: {
            user: 'direction@atempramalaga.es', // Your SMTP username
            pass: 'Gojulon=96', // Your SMTP password
        },
    });

    const resetLink = `http://94.156.71.30:4000/reset-password/${token}`;

    await transporter.sendMail({
        to: email,
        subject: 'Password Reset',
        html: `<p>Click <a href="${resetLink}">here</a> to reset your password.</p>`,
    });

    req.flash('success', 'Password reset link sent to your email');
    res.redirect('/login'); // Redirect to login or a confirmation page
});

// Reset Password Form
app.get('/reset-password/:token', async (req, res) => {
    const user = await User.findOne({
        resetToken: req.params.token,
        resetTokenExpiry: { $gt: Date.now() },
    });

    if (!user) {
        req.flash('error', 'Token is invalid or has expired');
        return res.redirect('/login');
    }

    res.render('reset-password', { token: req.params.token }); // Create this view
});

// Handle Reset Password Submission
app.post('/reset-password', async (req, res) => {
    const { token, password } = req.body;

    const user = await User.findOne({
        resetToken: token,
        resetTokenExpiry: { $gt: Date.now() },
    });

    if (!user) {
        req.flash('error', 'Token is invalid or has expired');
        return res.redirect('/login');
    }

    user.password = await bcrypt.hash(password, 10);
    user.resetToken = undefined; // Clear the reset token
    user.resetTokenExpiry = undefined; // Clear the expiry
    await user.save();

    req.flash('success', 'Password has been reset');
    res.redirect('/login');
});

// Middleware for authentication checks
function checkAuthenticated(req, res, next) {
  if (req.isAuthenticated()) {
    return next();
  }
  res.redirect('/welcome');
}

function checkNotAuthenticated(req, res, next) {
  if (req.isAuthenticated()) {
    return res.redirect('/');
  }
  next();
}

// Start the server
const PORT = process.env.PORT || 4000;
app.listen(PORT, () => {
  console.log(`Server Running on Port ${PORT}...`);
});
