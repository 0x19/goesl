[![License](http://img.shields.io/badge/license-MIT-blue.svg?style=flat)](https://github.com/0x19/goesl/tree/master/LICENSE)
[![Build Status](https://travis-ci.org/0x19/goesl.svg)](https://travis-ci.org/0x19/goesl)
[![Go 1.3 Ready](https://img.shields.io/badge/Go%201.3-Ready-green.svg?style=flat)]()
[![Go 1.4 Ready](https://img.shields.io/badge/Go%201.4-Ready-green.svg?style=flat)]()
[![Go 1.5 Ready](https://img.shields.io/badge/Go%201.5-Ready-green.svg?style=flat)]()

##FreeSWITCH Event Socket Library Wrapper for Go

GoESL is a small wrapper around [FreeSWITCH](https://freeswitch.org/) [Event Socket Library](https://wiki.freeswitch.org/wiki/Event_Socket_Library) written in [Go](http://golang.org).

Point of this library is to fully implement FreeSWITCH ESL and bring outbound server as inbound client to you, fellow Go developer :)

### WARNING

Before using this code, please read following discussion: https://github.com/0x19/goesl/discussions/35

In short, I don't have time right now contributing to this project.


### TODO?

You can find what still needs to be done at [GoESL TODO](https://github.com/0x19/goesl/blob/master/TODO.md)


### Examples

There are few different types of examples that can be found at [GoESL Examples](https://github.com/0x19/goesl/tree/master/examples).

Feel free to suggest more examples :)

### Logging

GoESL now uses [logrus](https://github.com/sirupsen/logrus) for structured logging. The underlying logrus logger is exposed directly as `goesl.Logger`, giving you full access to all logrus functionality including atomic operations, structured logging with fields, hooks, and advanced configuration.

#### Direct Logger Access

The most powerful way to configure logging is to use the exposed logger directly:

```go
import (
    "github.com/0x19/goesl"
    "github.com/sirupsen/logrus"
)

// Set log level using logrus types (thread-safe with built-in atomics)
goesl.Logger.SetLevel(logrus.DebugLevel)

// Use any logrus formatter
goesl.Logger.SetFormatter(&logrus.JSONFormatter{})

// Add structured logging with fields
goesl.Logger.WithFields(logrus.Fields{
    "user_id": 123,
    "action":  "login",
}).Info("User logged in")

// Use context-aware logging
goesl.Logger.WithField("component", "auth").Warn("Authentication failed")
```

#### Convenience Functions (Backward Compatibility)

For backward compatibility, the original logging functions are still available:

```go
goesl.Debug("Debug message")
goesl.Info("Info message")
goesl.Warning("Warning message")
goesl.Error("Error message")
goesl.Fatal("Fatal message")
goesl.Panic("Panic message")
goesl.Trace("Trace message")
```

#### Environment Variables

You can also configure logging via environment variables:

```bash
# Set log level (panic, fatal, error, warn, info, debug, trace)
export GOESL_LOG_LEVEL=debug

# Set log format (text or json)
export GOESL_LOG_FORMAT=json
```

#### Advanced Usage Examples

```go
package main

import (
    "github.com/0x19/goesl"
    "github.com/sirupsen/logrus"
)

func main() {
    // Configure logger directly with full logrus power
    goesl.Logger.SetLevel(logrus.TraceLevel)
    goesl.Logger.SetFormatter(&logrus.JSONFormatter{
        PrettyPrint: true,
    })

    // Structured logging
    logger := goesl.Logger.WithFields(logrus.Fields{
        "service": "freeswitch-client",
        "version": "1.0.0",
    })

    logger.Info("Service starting")

    // Context-aware logging
    goesl.Logger.WithField("call_id", "123").Debug("Processing call")

    // Use all logrus features: hooks, custom formatters, etc.
    // Check current level
    if goesl.Logger.IsLevelEnabled(logrus.DebugLevel) {
        goesl.Logger.Debug("Debug logging is enabled")
    }
}
```

This approach gives you the full power of logrus while maintaining backward compatibility with the original GoESL logging functions.### Contributions / Issues?

Please reach me over nevio.vesic@gmail.com or visit my [website](http://www.neviovesic.com/) or submit new [issue](https://github.com/0x19/goesl/issues/new). I'd prefer tho if you would submit [issue](https://github.com/0x19/goesl/issues/new).


### License

The MIT License (MIT)

Copyright (c) 2015 Nevio Vesic

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
