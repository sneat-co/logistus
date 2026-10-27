import { addIcons } from 'ionicons';
import * as icons from 'ionicons/icons';
import { setupTestEnvironment } from '@sneat/core/testing';

// Use shipped SVGs so unit rendering does not fetch /svg assets from a server.
addIcons(icons);

setupTestEnvironment();
