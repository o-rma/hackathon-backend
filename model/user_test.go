package model

import (
	"errors"
	"strings"
	"testing"
)

func TestUser_Validate(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
	}{
		{
			name:    "正常系: 境界値下限(名前1文字・年齢20歳)",
			user:    User{Name: "a", Age: 20},
			wantErr: false,
		},
		{
			name:    "正常系: 境界値上限(名前50文字・年齢80歳)",
			user:    User{Name: strings.Repeat("a", 50), Age: 80},
			wantErr: false,
		},
		{
			name:    "異常系: 名前が空文字",
			user:    User{Name: "", Age: 25},
			wantErr: true,
		},
		{
			name:    "異常系: 名前が51文字",
			user:    User{Name: strings.Repeat("a", 51), Age: 25},
			wantErr: true,
		},
		{
			name:    "異常系: 年齢が19歳",
			user:    User{Name: "taro", Age: 19},
			wantErr: true,
		},
		{
			name:    "異常系: 年齢が81歳",
			user:    User{Name: "taro", Age: 81},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				} else if !errors.Is(err, ErrInvalidUser) {
					t.Errorf("expected ErrInvalidUser, got %v", err)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}