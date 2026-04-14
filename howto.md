Bagaimana Jika Entitas Bertambah? (Scalability)
Misalkan besok kamu menambah fitur Product:

Buat provider.ProvideProductModule(db).

Tambah field ProductHandler di Container (file container.go).

Tambah fungsi GetProductHandler() di Container.

Tambah fungsi GetProductHandler() di Interface AppContainer (file route.go).

Tambah rute baru di MapRoutes.
