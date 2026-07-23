import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {UserEventsSharedWorker} from './worker.ts';

// Mock window.config
const mockConfig = {
  appSubUrl: '/test',
  sharedWorkerUri: '/js/eventsource.sharedworker.js',
};

describe('worker', () => {
  let mockSharedWorker: MockSharedWorker;
  let originalSharedWorker: typeof SharedWorker;

  class MockSharedWorker {
    port = {
      postMessage: vi.fn(),
      start: vi.fn(),
      close: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    };

    addEventListener = vi.fn();
    removeEventListener = vi.fn();
  }

  beforeEach(() => {
    vi.clearAllMocks();

    // Mock window.config
    window.config = mockConfig as any;

    // Mock SharedWorker constructor
    originalSharedWorker = window.SharedWorker;
    window.SharedWorker = MockSharedWorker as any;

    mockSharedWorker = new MockSharedWorker();
    vi.spyOn(window, 'SharedWorker').mockImplementation(() => mockSharedWorker as any);
  });

  afterEach(() => {
    window.SharedWorker = originalSharedWorker;
    vi.clearAllMocks();
    window.removeEventListener('beforeunload', () => {});
  });

  describe('UserEventsSharedWorker', () => {
    it('should create SharedWorker with correct URL', () => {
      new UserEventsSharedWorker('test-worker');

      expect(window.SharedWorker).toHaveBeenCalledWith('/js/eventsource.sharedworker.js', 'test-worker');
    });

    it('should send start message on construction', () => {
      new UserEventsSharedWorker();

      expect(mockSharedWorker.port.postMessage).toHaveBeenCalledWith({
        type: 'start',
        url: `${window.location.origin}/test/user/events`,
      });
    });

    it('should handle worker errors', () => {
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      new UserEventsSharedWorker();

      // Trigger error event
      const errorHandler = mockSharedWorker.addEventListener.mock.calls.find(
        call => call[0] === 'error'
      )?.[1];

      if (errorHandler) {
        errorHandler({message: 'Test error'});
      }

      expect(consoleErrorSpy).toHaveBeenCalled();
      consoleErrorSpy.mockRestore();
    });

    it('should handle message errors', () => {
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      new UserEventsSharedWorker();

      // Trigger messageerror event
      const messageErrorHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
        call => call[0] === 'messageerror'
      )?.[1];

      if (messageErrorHandler) {
        messageErrorHandler();
      }

      expect(consoleErrorSpy).toHaveBeenCalledWith('unable to deserialize message');
      consoleErrorSpy.mockRestore();
    });

    it('should close worker on beforeunload', () => {
      new UserEventsSharedWorker();

      // Trigger beforeunload event
      window.dispatchEvent(new Event('beforeunload'));

      expect(mockSharedWorker.port.postMessage).toHaveBeenCalledWith({type: 'close'});
      expect(mockSharedWorker.port.close).toHaveBeenCalled();
    });

    describe('addMessageEventListener', () => {
      it('should handle error messages', () => {
        const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        // Get the message handler
        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        if (messageHandler) {
          messageHandler({data: {type: 'error', data: 'Test error'}});
        }

        expect(consoleErrorSpy).toHaveBeenCalledWith('worker port event error', {type: 'error', data: 'Test error'});
        consoleErrorSpy.mockRestore();
      });

      it('should handle logout messages', () => {
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        if (messageHandler) {
          messageHandler({data: {type: 'logout', data: 'here'}});
        }

        expect(mockSharedWorker.port.postMessage).toHaveBeenCalledWith({type: 'close'});
        expect(mockSharedWorker.port.close).toHaveBeenCalled();
      });

      it('should ignore logout messages not from current tab', () => {
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        if (messageHandler) {
          messageHandler({data: {type: 'logout', data: 'other-tab'}});
        }

        // Should not close worker for logout from other tabs
        expect(mockSharedWorker.port.close).not.toHaveBeenCalled();
      });

      it('should handle close messages', () => {
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        if (messageHandler) {
          messageHandler({data: {type: 'close'}});
        }

        expect(mockSharedWorker.port.postMessage).toHaveBeenCalledWith({type: 'close'});
        expect(mockSharedWorker.port.close).toHaveBeenCalled();
      });

      it('should handle unknown message types', () => {
        const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        if (messageHandler) {
          messageHandler({data: null});
        }

        expect(consoleErrorSpy).toHaveBeenCalledWith('unknown worker message event', {data: null});
        consoleErrorSpy.mockRestore();
      });

      it('should call user listener for valid messages', () => {
        const worker = new UserEventsSharedWorker();
        const listener = vi.fn();

        worker.addMessageEventListener(listener);

        const messageHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'message'
        )?.[1];

        const testEvent = {data: {type: 'test', data: 'test-data'}};
        if (messageHandler) {
          messageHandler(testEvent);
        }

        expect(listener).toHaveBeenCalledWith(testEvent);
      });

      it('should handle port errors', () => {
        const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
        const worker = new UserEventsSharedWorker();

        worker.addMessageEventListener(vi.fn());

        const errorHandler = mockSharedWorker.port.addEventListener.mock.calls.find(
          call => call[0] === 'error'
        )?.[1];

        if (errorHandler) {
          errorHandler(new Error('Port error'));
        }

        expect(consoleErrorSpy).toHaveBeenCalled();
        consoleErrorSpy.mockRestore();
      });
    });

    describe('startPort', () => {
      it('should start the port', () => {
        const worker = new UserEventsSharedWorker();

        worker.startPort();

        expect(mockSharedWorker.port.start).toHaveBeenCalled();
      });
    });
  });
});