package main

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Bagian 1: Penyimpanan memori dan fungsi bantuan untuk handler
var students []Student
var nextID = 1

func findStudentIndex(id int) int {
	for i := range students {
		if students[i].ID == id {
			return i
		}
	}
	return -1
}

// cocokPencarian memeriksa apakah kata kunci pencarian muncul di nama mahasiswa.
func cocokPencarian(s Student, kata string) bool {
	kata = strings.ToLower(kata)
	return strings.Contains(strings.ToLower(s.Name), kata)
}

func paramID(c *fiber.Ctx) (int, bool) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

// Bagian 2: Handler GET Daftar Mahasiswa (dengan filter, sort, dan pagination)
func listStudents(c *fiber.Ctx) error {
	q := parseListQuery(c)

	// 1) Saring (Filter)
	hasil := []Student{}
	for _, s := range students {
		if q.IsActive != nil && s.IsActive != *q.IsActive {
			continue
		}
		if q.Search != "" && !cocokPencarian(s, q.Search) {
			continue
		}
		hasil = append(hasil, s)
	}

	// 2) Urutkan (Sort)
	sort.SliceStable(hasil, func(i, j int) bool {
		var lebihKecil bool
		switch q.Sort {
		case "nim":
			lebihKecil = hasil[i].NIM < hasil[j].NIM
		case "name":
			lebihKecil = hasil[i].Name < hasil[j].Name
		case "grade":
			lebihKecil = hasil[i].Grade < hasil[j].Grade
		case "created_at":
			lebihKecil = hasil[i].CreatedAt.Before(hasil[j].CreatedAt)
		default: // Bawaannya adalah "id"
			lebihKecil = hasil[i].ID < hasil[j].ID
		}

		if q.Order == "desc" {
			return !lebihKecil
		}
		return lebihKecil
	})

	// 3) Potong sesuai halaman (Pagination)
	total := len(hasil)
	totalPages := (total + q.Limit - 1) / q.Limit
	mulai := (q.Page - 1) * q.Limit
	if mulai > total {
		mulai = total
	}
	akhir := mulai + q.Limit
	if akhir > total {
		akhir = total
	}

	return okList(c, "daftar mahasiswa berhasil diambil", hasil[mulai:akhir], &Meta{
		Page: q.Page, Limit: q.Limit, Total: total, TotalPages: totalPages,
	})
}

// Bagian 3: Handler GET Detail Satu Mahasiswa
func getStudent(c *fiber.Ctx) error {
	id, valid := paramID(c)
	if !valid {
		return fail(c, fiber.StatusBadRequest, "id harus berupa angka positif") // 400 Bad Request
	}

	i := findStudentIndex(id)
	if i == -1 {
		return fail(c, fiber.StatusNotFound, "mahasiswa tidak ditemukan") // 404 Not Found
	}

	return ok(c, "mahasiswa ditemukan", students[i])
}

func createStudent(c *fiber.Ctx) error {
	var req CreateStudentRequest

	// Membaca body JSON dari request klien
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid") // 400 Bad Request
	}

	errs := map[string]string{}
	req.Name = strings.TrimSpace(req.Name)
	req.NIM = strings.TrimSpace(req.NIM)

	// Validasi input kosong
	if req.Name == "" {
		errs["name"] = "nama wajib diisi"
	}
	if req.NIM == "" {
		errs["nim"] = "nim wajib diisi"
	}
	// Validasi rentang nilai yang masuk akal
	if req.Grade < 0 || req.Grade > 100 {
		errs["grade"] = "nilai harus berada di antara 0 dan 100"
	}

	// Mengecek apakah NIM sudah ada (menghindari duplikasi)
	for _, s := range students {
		if strings.EqualFold(s.NIM, req.NIM) {
			return fail(c, fiber.StatusConflict, "mahasiswa dengan NIM tersebut sudah ada") // 409 Conflict
		}
	}

	// Jika ada error pada validasi umum, kembalikan 422 Unprocessable Entity
	if len(errs) > 0 {
		return failValidation(c, errs)
	}

	// Membuat objek mahasiswa baru
	baru := Student{
		ID:        nextID,
		NIM:       req.NIM,
		Name:      req.Name,
		Grade:     req.Grade,
		IsActive:  true, // Nilai default mahasiswa baru adalah aktif
		CreatedAt: time.Now(),
	}

	// Memasukkan ke dalam array dan menambah nextID untuk data berikutnya
	students = append(students, baru)
	nextID++

	// Mengembalikan 201 Created beserta header Location yang berisi URL data baru
	return created(c, "mahasiswa berhasil ditambahkan", baru, "/api/v1/students/"+strconv.Itoa(baru.ID))
}

// PUT mengganti SELURUH isi. Field yang tidak dikirim akan memicu error validasi.
func replaceStudent(c *fiber.Ctx) error {
	id, valid := paramID(c)
	if !valid {
		return fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	i := findStudentIndex(id)
	if i == -1 {
		return fail(c, fiber.StatusNotFound, "mahasiswa tidak ditemukan")
	}

	var req ReplaceStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	errs := map[string]string{}
	req.Name = strings.TrimSpace(req.Name)
	req.NIM = strings.TrimSpace(req.NIM)

	if req.Name == "" {
		errs["name"] = "nama wajib diisi pada PUT"
	}
	if req.NIM == "" {
		errs["nim"] = "nim wajib diisi pada PUT"
	}
	if req.Grade < 0 || req.Grade > 100 {
		errs["grade"] = "nilai harus berada di antara 0 dan 100 pada PUT"
	}

	// Cek NIM ganda (pastikan bukan NIM miliknya sendiri yang sedang dicek)
	for j, s := range students {
		if j != i && strings.EqualFold(s.NIM, req.NIM) {
			errs["nim"] = "nim sudah dipakai oleh mahasiswa lain"
			break
		}
	}

	if len(errs) > 0 {
		return failValidation(c, errs)
	}

	// Menimpa seluruh data
	students[i].NIM = req.NIM
	students[i].Name = req.Name
	students[i].Grade = req.Grade
	students[i].IsActive = req.IsActive

	return ok(c, "mahasiswa berhasil diganti seluruhnya", students[i])
}

// PATCH hanya mengubah field yang benar-benar dikirim.
func patchStudent(c *fiber.Ctx) error {
	id, valid := paramID(c)
	if !valid {
		return fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	i := findStudentIndex(id)
	if i == -1 {
		return fail(c, fiber.StatusNotFound, "mahasiswa tidak ditemukan")
	}

	var req PatchStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if req.NIM == nil && req.Name == nil && req.Grade == nil && req.IsActive == nil {
		return fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	errs := map[string]string{}

	if req.Name != nil {
		nama := strings.TrimSpace(*req.Name)
		if nama == "" {
			errs["name"] = "nama tidak boleh kosong"
		} else {
			students[i].Name = nama
		}
	}

	if req.NIM != nil {
		nim := strings.TrimSpace(*req.NIM)
		if nim == "" {
			errs["nim"] = "nim tidak boleh kosong"
		} else {
			// Cek NIM ganda
			nimGanda := false
			for j, s := range students {
				if j != i && strings.EqualFold(s.NIM, nim) {
					nimGanda = true
					break
				}
			}
			if nimGanda {
				errs["nim"] = "nim sudah dipakai oleh mahasiswa lain"
			} else {
				students[i].NIM = nim
			}
		}
	}

	if req.Grade != nil {
		if *req.Grade < 0 || *req.Grade > 100 {
			errs["grade"] = "nilai harus berada di antara 0 dan 100"
		} else {
			students[i].Grade = *req.Grade
		}
	}

	// Jika validasi satuan gagal, kembalikan error sebelum mengembalikan respons sukses
	if len(errs) > 0 {
		return failValidation(c, errs)
	}

	// Update bool terpisah karena tidak perlu validasi kosong/rentang angka
	if req.IsActive != nil {
		students[i].IsActive = *req.IsActive
	}

	return ok(c, "mahasiswa berhasil diperbarui sebagian", students[i])
}

func deleteStudent(c *fiber.Ctx) error {
	id, valid := paramID(c)
	if !valid {
		return fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	i := findStudentIndex(id)
	if i == -1 {
		return fail(c, fiber.StatusNotFound, "mahasiswa tidak ditemukan")
	}

	// Menghapus elemen dari array Go dengan teknik memotong slice
	students = append(students[:i], students[i+1:]...)

	// Mengembalikan status 204: berhasil, dan tidak ada body JSON yang dikirim
	return noContent(c)
}
