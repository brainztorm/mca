'use strict';
const { createApp } = require('./app');

const port = Number(process.env.PORT || 3000);
createApp().listen(port, process.env.HOST || '0.0.0.0', () => console.log(`demo-app à l'écoute sur ${port}`));
