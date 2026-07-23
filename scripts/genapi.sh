goctl api go -api docs/apimind.api -dir api
# goctl appends a blank line to the source file; keep the committed contract
# normalized so repeated generation leaves the worktree unchanged.
perl -0pi -e 's/\n+\z/\n/' docs/apimind.api
rm -rf api/etc
rm -rf api/internal/config 

# Several routes use hand-written grouped handlers or direct service handlers.
# goctl cannot detect those ownership choices from filenames, so remove only
# the duplicate/stub files it recreates for those already-owned operations.
rm -f \
  api/internal/handler/apimind/deleteadvmockcasehandler.go \
  api/internal/handler/apimind/getadvmockcasehandler.go \
  api/internal/handler/apimind/getadvmockhandler.go \
  api/internal/handler/apimind/getwikideschandler.go \
  api/internal/handler/apimind/hideadvmockcasehandler.go \
  api/internal/handler/apimind/saveadvmockcasehandler.go \
  api/internal/handler/apimind/saveadvmockhandler.go \
  api/internal/handler/apimind/updatewikideschandler.go \
  api/internal/logic/apimind/createdoclogic.go \
  api/internal/logic/apimind/deleteadvmockcaselogic.go \
  api/internal/logic/apimind/deletedoclogic.go \
  api/internal/logic/apimind/exportdochtmllogic.go \
  api/internal/logic/apimind/exportplugindatalogic.go \
  api/internal/logic/apimind/exportprojectdocshtmllogic.go \
  api/internal/logic/apimind/exportswaggerplugindatalogic.go \
  api/internal/logic/apimind/exportworkspacedocshtmllogic.go \
  api/internal/logic/apimind/getadvmockcaselogic.go \
  api/internal/logic/apimind/getadvmocklogic.go \
  api/internal/logic/apimind/getdoclogic.go \
  api/internal/logic/apimind/getwikidesclogic.go \
  api/internal/logic/apimind/hideadvmockcaselogic.go \
  api/internal/logic/apimind/listdocslogic.go \
  api/internal/logic/apimind/movedoclogic.go \
  api/internal/logic/apimind/saveadvmockcaselogic.go \
  api/internal/logic/apimind/saveadvmocklogic.go \
  api/internal/logic/apimind/updatedoclogic.go \
  api/internal/logic/apimind/updatewikidesclogic.go \
  api/internal/logic/apimind/workspacedocsprojectlogic.go
