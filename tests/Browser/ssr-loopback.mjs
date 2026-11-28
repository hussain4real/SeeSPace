import assert from 'node:assert/strict';
import { Server } from 'node:net';

// Test-process transport only: run the unchanged generated SSR entry on an ephemeral loopback socket.
const listen = Reflect.get(Server.prototype, 'listen');
Server.prototype.listen = function (options, ...args) {
    assert.equal(
        options.port,
        13714,
        'Expected the configured Inertia SSR listener.',
    );
    this.once('listening', () =>
        process.send({ ssrPort: this.address().port }),
    );
    return Reflect.apply(listen, this, [
        { ...options, host: '127.0.0.1', port: 0 },
        ...args,
    ]);
};
