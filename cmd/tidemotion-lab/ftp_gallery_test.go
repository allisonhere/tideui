package main

import (
	"strings"
	"testing"
	"time"

	"github.com/allisonhere/tideui"
	"github.com/charmbracelet/lipgloss"
)
func TestFTPGraphGallery(t *testing.T) {
	m:=newModel()
	m.scene=5
	for _,size:=range [][2]int{{48,16},{80,24},{160,48}} {
		m.width,m.height=size[0],size[1]
		m.ftp.peak=make([]float64,m.width/3)
		m.ftp.advance(250*time.Millisecond)
		for i:=range ftpStyles {
			m.ftp.style=i
			for j:=range ftpPalettes {
				m.ftp.palette=j
				v:=m.ftpView(tideui.BuiltinThemes[0])
				lines:=strings.Split(v,"\n")
				if len(lines)!=m.height {t.Fatalf("style %d rows %d",i,len(lines))}
				for _,line:=range lines {if lipgloss.Width(line)>m.width {t.Fatalf("style %d width %d",i,lipgloss.Width(line))}}
			}
		}
	}
}
func TestFTPSharedHistory(t *testing.T) {
	f:=newFTPGallery()
	v:=f.sample(0,0,1)
	f.advance(250*time.Millisecond)
	if v==f.sample(0,0,1)||f.elapsed!=.25 {t.Fatal("history did not advance")}
}
