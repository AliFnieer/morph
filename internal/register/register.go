// Package register links every built-in converter into the binary. Import it
// for its side effects; each converter registers itself during init.
package register

import (
	_ "github.com/AliFnieer/morph/internal/converters/archive"
	_ "github.com/AliFnieer/morph/internal/converters/audio"
	_ "github.com/AliFnieer/morph/internal/converters/data"
	_ "github.com/AliFnieer/morph/internal/converters/epub"
	_ "github.com/AliFnieer/morph/internal/converters/html"
	_ "github.com/AliFnieer/morph/internal/converters/image"
	_ "github.com/AliFnieer/morph/internal/converters/odf"
	_ "github.com/AliFnieer/morph/internal/converters/office"
	_ "github.com/AliFnieer/morph/internal/converters/ooxml"
	_ "github.com/AliFnieer/morph/internal/converters/pdf"
	_ "github.com/AliFnieer/morph/internal/converters/raw"
	_ "github.com/AliFnieer/morph/internal/converters/rtf"
	_ "github.com/AliFnieer/morph/internal/converters/text"
	_ "github.com/AliFnieer/morph/internal/converters/vector"
	_ "github.com/AliFnieer/morph/internal/converters/video"
)
