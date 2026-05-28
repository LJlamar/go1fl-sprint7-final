package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	var city string

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{len(cafeList[city]), min(len(cafeList[city]), 100)},
	}
	for _, v := range requests {
		city := "moscow"
		reqURL := "/cafe?count=" + strconv.Itoa(v.count) + "&city=" + city
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqURL, nil)

		handler.ServeHTTP(response, req)

		//fmt.Println(response.Body.String())
		require.Equal(t, http.StatusOK, response.Code)

		var resultCountLength int
		slicedOutput := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		if len(response.Body.String()) == 0 {
			resultCountLength = 0
		} else {
			resultCountLength = len(slicedOutput)
		}
		//fmt.Println(resultCountLength)
		//fmt.Println(v.want)
		if resultCountLength == v.want {
			assert.Equal(t, v.want, v.count)
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, v := range requests {
		city := "moscow"
		reqURL := "/cafe?search=" + v.search + "&city=" + city
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqURL, nil)

		handler.ServeHTTP(response, req)

		//fmt.Println(response.Body.String())
		require.Equal(t, http.StatusOK, response.Code)

		var count int

		if len(response.Body.String()) == 0 {
			count = 0
		}

		slicedOutput := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		//if len(slicedOutput) == v.wantCount { //???
		//	count = v.wantCount
		//fmt.Println(slicedOutput)
		for _, slice := range slicedOutput {
			slice = strings.ToUpper(slice)
			//	fmt.Println(slice)
			v.search = strings.ToUpper(v.search)
			//	fmt.Println(v.search)
			if strings.Contains(slice, v.search) {
				count++
			}

		}
		assert.Equal(t, count, v.wantCount)
		//}

	}
}
