package middleware
import (
	"errors"
	"net/http"
	"github.com/smeet07/goapi/api"
	"github.com/smeet07/goapi/internal/tools"
	log "github.com/sirupsen/logrus"
)
var UnAuthorizedError=errors.New("Invalid username or token")
func Authorization()