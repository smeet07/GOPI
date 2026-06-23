package main
import (
	"fmt"
	"net/http"
	"github.com/go-chi/chi"
	"github.com/smeet07/goapi/internal/handlers"
	log "github.com/sirupsen/logrus"
)
func main(){
	log.SetReportCaller(true)
	var r *chi.Mux=chi.NewRouter()
	handler.Handler(r)
	fmt.Println("Starting Go API service")
	err:=http.ListenAndServce("localhost:8000",r)
	if err!=nil{
		log.Error(err)
	}

}
