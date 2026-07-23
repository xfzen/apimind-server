# YApi API Completeness Matrix

Source of truth: `apimind/js-server/router.js` and `apimind/js-server/controllers/*.js`.

Status values:

- `implemented`: route exists in Go and current implementation is non-stub or handler-backed.
- `implement`: route must be implemented in the API completeness phase.
- `p3-deferred-with-compatible-response`: route is deferred, but the Go server must return a compatible disabled response if called over HTTP.
- `removed-with-evidence`: route is outside the core Go server boundary; evidence must cite old plugin/Web behavior.

## Coverage Deltas

| Gap | Evidence | Required action |
| --- | --- | --- |
| Old `open` routes are missing from current Go contract | `apimind/js-server/router.js` exposes `/api/open/project_interface_data`, `/api/open/run_auto_test`, `/api/open/import_data`; current `apimind/docs/apis` has no `open.api` | Add `docs/apis/open.api`, regenerate, implement, and test |
| Old `test` routes are missing from current Go contract | `apimind/js-server/router.js` exposes `/api/test/*`; `apimind/js-server/controllers/test.js` implements echo/upload/status helpers | Add `docs/apis/test.api`, regenerate, implement, and test |
| Several old interface helper routes are missing from current Go contract | The old router exposes `getCatMenu`, `list_open`, and `get_custom_field`; Web uses `getCatMenu` in the project data screen | Implement core helper routes or document removal with route-level evidence |
| Old `/api/user/project` is missing from current Go contract | Old router exposes `user.project` in `apimind/js-server/controllers/user.js` | Add and implement with user project list semantics |
| Arbitrary plugin routes are dynamic | `apimind/js-server/router.js` registers plugin routes through `addPluginRouter`; `apimind/js-client/plugin.js` describes export/import plugin routes | Keep arbitrary plugin runtime in P3, but implement bundled advanced mock route already in Go contract |

## Matrix

| Area | Method | Route | Old router action | Old controller | Web caller | Go contract | Current implementation | Target status | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| group | GET | `/api/group/get_mygroup` | `group.getMyGroup` | `controllers/group.js` | home/group reducers | present | non-stub logic | implemented | P0 home chain |
| group | GET | `/api/group/list` | `group.list` | `controllers/group.js` | home/group reducers | present | non-stub logic | implemented | P0 home chain |
| group | POST | `/api/group/add` | `group.add` | `controllers/group.js` | group setting | present | non-stub logic | implemented | group CRUD main path |
| group | POST | `/api/group/up` | `group.up` | `controllers/group.js` | group setting | present | non-stub logic | implemented | group CRUD main path |
| group | POST | `/api/group/del` | `group.del` | `controllers/group.js` | group setting | present | non-stub logic | implemented | group CRUD main path |
| group | POST | `/api/group/add_member` | `group.addMember` | `controllers/group.js` | group members UI | present | generated logic stub | implement | member mutation path |
| group | POST | `/api/group/change_member_role` | `group.changeMemberRole` | `controllers/group.js` | group members UI | present | generated logic stub | implement | member mutation path |
| group | POST | `/api/group/del_member` | `group.delMember` | `controllers/group.js` | group members UI | present | generated logic stub | implement | member mutation path |
| group | GET | `/api/group/get_member_list` | `group.getMemberList` | `controllers/group.js` | group members UI | present | generated logic stub | implement | member listing path |
| group | GET | `/api/group/get` | `group.get` | `controllers/group.js` | group/project views | present | non-stub logic | implemented | P0 home chain |
| user | POST | `/api/user/login` | `user.login` | `controllers/user.js` | login reducer | present | custom handler | implemented | cookie/session compatibility |
| user | POST | `/api/user/reg` | `user.reg` | `controllers/user.js` | registration reducer | present | custom handler | implemented | basic registration path |
| user | GET | `/api/user/list` | `user.list` | `controllers/user.js` | user admin list | present | generated logic stub | implement | user admin path |
| user | GET | `/api/user/find` | `user.findById` | `controllers/user.js` | profile page | present | generated logic stub | implement | user profile path |
| user | POST | `/api/user/update` | `user.update` | `controllers/user.js` | profile page | present | generated logic stub | implement | profile update path |
| user | POST | `/api/user/del` | `user.del` | `controllers/user.js` | user admin list | present | generated logic stub | implement | user admin path |
| user | GET | `/api/user/status` | `user.getLoginStatus` | `controllers/user.js` | app bootstrap | present | custom handler | implemented | P0 login status |
| user | GET | `/api/user/logout` | `user.logout` | `controllers/user.js` | header/logout | present | custom handler | implemented | cookie clearing path |
| user | ALL | `/api/user/login_by_token` | `user.loginByToken` | `controllers/user.js` | commented QSSO hook | missing | missing | p3-deferred-with-compatible-response | third-party login hook |
| user | ALL | `/api/user/login_by_ldap` | `user.getLdapAuth` | `controllers/user.js` | login reducer | present as POST | compatible disabled response | p3-deferred-with-compatible-response | LDAP real binding is P3; route returns YApi envelope instead of empty 200 |
| user | GET | `/api/user/up_study` | `user.upStudy` | `controllers/user.js` | guide flow | present | generated logic stub | implement | study flag path |
| user | POST | `/api/user/change_password` | `user.changePassword` | `controllers/user.js` | profile page | present | generated logic stub | implement | profile password path |
| user | GET | `/api/user/search` | `user.search` | `controllers/user.js` | member autocomplete | present | generated logic stub | implement | user lookup path |
| user | GET | `/api/user/project` | `user.project` | `controllers/user.js` | old user project view/open API | missing | missing | implement | old router exposes route |
| user | GET | `/api/user/avatar` | `user.avatar` | `controllers/user.js` | header/profile avatars | present | generated logic stub/handler | implement | binary/default avatar path |
| user | POST | `/api/user/upload_avatar` | `user.uploadAvatar` | `controllers/user.js` | profile upload | present | generated logic stub/handler | implement | avatar persistence path |
| project | POST | `/api/project/upset` | `project.upSet` | `controllers/project.js` | project setting | present | generated logic stub | implement | project update shortcut |
| project | GET | `/api/project/get_env` | `project.getEnv` | `controllers/project.js` | interface runner/collection | present | generated logic stub | implement | env read path |
| project | POST | `/api/project/add` | `project.add` | `controllers/project.js` | add project page | present | non-stub logic | implemented | P1 project path |
| project | GET | `/api/project/list` | `project.list` | `controllers/project.js` | home/group page | present | non-stub logic | implemented | P0 home chain |
| project | GET | `/api/project/get` | `project.get` | `controllers/project.js` | project pages | present | non-stub logic | implemented | P1 project path |
| project | POST | `/api/project/up` | `project.up` | `controllers/project.js` | project setting | present | non-stub logic | implemented | P1 project path |
| project | POST | `/api/project/del` | `project.del` | `controllers/project.js` | project card/setting | present | non-stub logic | implemented | P1 project path |
| project | POST | `/api/project/add_member` | `project.addMember` | `controllers/project.js` | project members UI | present | generated logic stub | implement | member mutation path |
| project | POST | `/api/project/del_member` | `project.delMember` | `controllers/project.js` | project members UI | present | generated logic stub | implement | member mutation path |
| project | POST | `/api/project/change_member_role` | `project.changeMemberRole` | `controllers/project.js` | project members UI | present | generated logic stub | implement | member mutation path |
| project | POST | `/api/project/change_member_email_notice` | `project.changeMemberEmailNotice` | `controllers/project.js` | project members UI | present | generated logic stub | implement | member notice path |
| project | GET | `/api/project/get_member_list` | `project.getMemberList` | `controllers/project.js` | project members UI | present | generated logic stub | implement | member listing path |
| project | GET | `/api/project/search` | `project.search` | `controllers/project.js` | search UI | present | generated logic stub | implement | mixed search path |
| project | POST | `/api/project/up_env` | `project.upEnv` | `controllers/project.js` | project env setting | present | generated logic stub | implement | env write path |
| project | POST | `/api/project/up_tag` | `project.upTag` | `controllers/project.js` | project setting | present | generated logic stub | implement | tag write path |
| project | GET | `/api/project/token` | `project.token` | `controllers/project.js` | token setting/open API | present | generated logic stub | implement | token read path |
| project | GET | `/api/project/update_token` | `project.updateToken` | `controllers/project.js` | token setting | present | generated logic stub | implement | token rotate path |
| project | GET | `/api/project/check_project_name` | `project.checkProjectName` | `controllers/project.js` | add/copy project UI | present | non-stub logic | implemented | project validation path |
| project | POST | `/api/project/copy` | `project.copy` | `controllers/project.js` | project card | present | generated logic stub | implement | project copy path |
| project | GET | `/api/project/swagger_url` | `project.swaggerUrl` | `controllers/project.js` | project import UI | present | generated logic stub | implement | swagger import path |
| interface | POST | `/api/interface/add` | `interface.add` | `controllers/interface.js` | interface menu/form | present | non-stub logic | implemented | P1 interface path |
| interface | GET | legacy browser-extension download | `interface.downloadCrx` | `controllers/interface.js` | removed from current Web | absent | absent | removed-with-evidence | browser-extension integration was removed from the first ApiMind release |
| interface | GET | `/api/interface/getCatMenu` | `interface.getCatMenu` | `controllers/interface.js` | project data import UI | missing | missing | implement | Web caller in project data screen |
| interface | GET | `/api/interface/list` | `interface.list` | `controllers/interface.js` | interface reducer | present | non-stub logic | implemented | P1 interface path |
| interface | GET | `/api/interface/get` | `interface.get` | `controllers/interface.js` | interface reducer | present | non-stub logic | implemented | P1 interface path |
| interface | POST | `/api/interface/up` | `interface.up` | `controllers/interface.js` | interface edit form | present | non-stub logic | implemented | P1 interface path |
| interface | POST | `/api/interface/del` | `interface.del` | `controllers/interface.js` | interface menu | present | non-stub logic | implemented | P1 interface path |
| interface | POST | `/api/interface/interUpload` | `interface.interUpload` | `controllers/interface.js` | import UI | present | generated logic stub | implement | import path |
| interface | GET | `/api/interface/list_cat` | `interface.listByCat` | `controllers/interface.js` | interface reducer | present | non-stub logic | implemented | P1 interface path |
| interface | GET | `/api/interface/list_menu` | `interface.listByMenu` | `controllers/interface.js` | interface menu | present | non-stub logic | implemented | P1 interface path |
| interface | GET | `/api/interface/list_open` | `interface.listByOpen` | `controllers/interface.js` | open/API visibility | missing | missing | implement | old router exposes route |
| interface | POST | `/api/interface/add_cat` | `interface.addCat` | `controllers/interface.js` | interface menu | present | non-stub logic | implemented | P1 interface path |
| interface | POST | `/api/interface/up_cat` | `interface.upCat` | `controllers/interface.js` | interface menu | present | non-stub logic | implemented | P1 interface path |
| interface | POST | `/api/interface/del_cat` | `interface.delCat` | `controllers/interface.js` | interface menu | present | non-stub logic | implemented | P1 interface path |
| interface | GET | `/api/interface/get_custom_field` | `interface.getCustomField` | `controllers/interface.js` | custom field flow | missing | missing | implement | old router exposes route |
| interface | POST | `/api/interface/save` | `interface.save` | `controllers/interface.js` | import/save flow | present | generated logic stub | implement | import path |
| interface | POST | `/api/interface/up_index` | `interface.upIndex` | `controllers/interface.js` | interface menu sorting | present | generated logic stub | implement | order mutation path |
| interface | POST | `/api/interface/up_cat_index` | `interface.upCatIndex` | `controllers/interface.js` | interface menu sorting | present | generated logic stub | implement | order mutation path |
| interface | POST | `/api/interface/schema2json` | `interface.schema2json` | `controllers/interface.js` | schema preview | present | generated logic stub | implement | schema mock path |
| log | GET | `/api/log/list` | `log.list` | `controllers/log.js` | timeline/log UI | present | non-stub logic | implemented | P0 log list |
| log | POST | `/api/log/list_by_update` | `log.listByUpdate` | `controllers/log.js` | interface update log UI | present | generated logic stub | implement | update log path |
| follow | GET | `/api/follow/list` | `follow.list` | `controllers/follow.js` | follow page | present | generated logic stub | implement | follow list path |
| follow | POST | `/api/follow/add` | `follow.add` | `controllers/follow.js` | project card | present | generated logic stub | implement | follow mutation path |
| follow | POST | `/api/follow/del` | `follow.del` | `controllers/follow.js` | project card | present | generated logic stub | implement | follow mutation path |
| col | POST | `/api/col/add_col` | `col.addCol` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | collection CRUD path |
| col | POST | `/api/col/add_case_list` | `col.addCaseList` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | bulk case path |
| col | POST | `/api/col/clone_case_list` | `col.cloneCaseList` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | clone case path |
| col | GET | `/api/col/list` | `col.list` | `controllers/interfaceCol.js` | collection reducer | present | generated logic stub | implement | collection list path |
| col | GET | `/api/col/case_list` | `col.getCaseList` | `controllers/interfaceCol.js` | collection reducer | present | generated logic stub | implement | case list path |
| col | GET | `/api/col/case_list_by_var_params` | `col.getCaseListByVariableParams` | `controllers/interfaceCol.js` | collection reducer | present | generated logic stub | implement | variable case path |
| col | POST | `/api/col/add_case` | `col.addCase` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | case CRUD path |
| col | POST | `/api/col/up_case` | `col.upCase` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | case CRUD path |
| col | GET | `/api/col/case` | `col.getCase` | `controllers/interfaceCol.js` | collection reducer | present | generated logic stub | implement | case detail path |
| col | POST | `/api/col/up_col` | `col.upCol` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | collection CRUD path |
| col | POST | `/api/col/up_case_index` | `col.upCaseIndex` | `controllers/interfaceCol.js` | collection UI sorting | present | generated logic stub | implement | order mutation path |
| col | POST | `/api/col/up_col_index` | `col.upColIndex` | `controllers/interfaceCol.js` | collection UI sorting | present | generated logic stub | implement | order mutation path |
| col | GET | `/api/col/del_col` | `col.delCol` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | collection delete path |
| col | GET | `/api/col/del_case` | `col.delCase` | `controllers/interfaceCol.js` | collection UI | present | generated logic stub | implement | case delete path |
| col | POST | `/api/col/run_script` | `col.runCaseScript` | `controllers/interfaceCol.js` | collection runner | present | non-stub logic | implemented | P2 runner path |
| col | GET | `/api/col/case_env_list` | `col.getCaseEnvList` | `controllers/interfaceCol.js` | collection reducer | present | generated logic stub | implement | case env path |
| test | POST | `/api/test/post` | `test.testPost` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | GET | `/api/test/get` | `test.testGet` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | PUT | `/api/test/put` | `test.testPut` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | DELETE | `/api/test/delete` | `test.testDelete` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | HEAD | `/api/test/head` | `test.testHead` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | OPTIONS | `/api/test/options` | `test.testOptions` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | PATCH | `/api/test/patch` | `test.testPatch` | `controllers/test.js` | test/mock helper | missing | missing | implement | old router exposes echo route |
| test | POST | `/api/test/files/upload` | `test.testFilesUpload` | `controllers/test.js` | upload test helper | missing | missing | implement | old router exposes upload route |
| test | POST | `/api/test/single/upload` | `test.testSingleUpload` | `controllers/test.js` | upload test helper | missing | missing | implement | old router exposes upload route |
| test | POST | `/api/test/http/code` | `test.testHttpCode` | `controllers/test.js` | status-code test helper | missing | missing | implement | old router exposes status route |
| test | POST | `/api/test/raw` | `test.testRaw` | `controllers/test.js` | raw body test helper | missing | missing | implement | old router exposes raw route |
| test | GET | `/api/test/response` | `test.testResponse` | `controllers/test.js` | response test helper | missing | missing | implement | old router exposes raw response route |
| open | GET | `/api/open/project_interface_data` | `open.projectInterfaceData` | `controllers/open.js` | external/open API | missing | missing | implement | old router exposes open API |
| open | GET | `/api/open/run_auto_test` | `open.runAutoTest` | `controllers/open.js` | collection auto-test URL | missing | missing | implement | old router exposes open API |
| open | POST | `/api/open/import_data` | `open.importData` | `controllers/open.js` | external/open API | missing | missing | implement | old router exposes open API |
| plugin | GET | `/api/plugin/advmock/case/list` | bundled plugin route | bundled advanced mock | advanced mock reducer | present | implemented | implemented | current Go contract includes bundled plugin route; backed by `interface_case` lookup |
| plugin | ANY | `/api/plugin/export/*` | dynamic plugin route | plugin registration | export plugin modules | not modeled | missing | removed-with-evidence | arbitrary Node plugin runtime is P3; client plugin examples register dynamic export routes, not static core routes |
| plugin | ANY | `/api/plugin/import/*` | dynamic plugin route | plugin registration | import plugin modules | not modeled | missing | removed-with-evidence | arbitrary Node plugin runtime is P3; current Go core keeps explicit import paths only |
