//go:build windows

package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/lxn/walk"
)

var (
	appWindow *walk.MainWindow
	appTray   *walk.NotifyIcon
	appWorker *PrintWorker
)

// runApp inicializa a janela principal oculta, o ícone na bandeja e o worker.
func runApp() {
	var err error
	appWindow, err = walk.NewMainWindow()
	if err != nil {
		log.Fatalf("mainWindow: %v", err)
	}
	appWindow.SetVisible(false)

	appTray, err = walk.NewNotifyIcon(appWindow)
	if err != nil {
		log.Fatalf("notifyIcon: %v", err)
	}
	defer appTray.Dispose()

	if icon := loadTrayIcon(); icon != nil {
		_ = appTray.SetIcon(icon)
	}
	_ = appTray.SetToolTip("BoraPede Impressão")
	_ = appTray.SetVisible(true)

	cfg, _ := loadConfig()
	appWorker = NewPrintWorker(cfg)

	buildTrayMenu(cfg)

	// Atualiza o tooltip da bandeja com o status do worker (thread seguro via Synchronize)
	go func() {
		for status := range appWorker.StatusCh() {
			s := status
			appWindow.Synchronize(func() {
				tip := "BoraPede — " + s
				if len(tip) > 63 {
					tip = tip[:63]
				}
				_ = appTray.SetToolTip(tip)
			})
		}
	}()

	// Abre configuração automaticamente se não estiver configurado
	if !cfg.IsValid() {
		openSettingsDialog()
	}

	appWorker.Start()
	appWindow.Run()
}

func buildTrayMenu(cfg Config) {
	addAction := func(text string, handler func()) {
		a := walk.NewAction()
		_ = a.SetText(text)
		a.Triggered().Attach(handler)
		_ = appTray.ContextMenu().Actions().Add(a)
	}

	addAction("Configurar", openSettingsDialog)
	addAction("Imprimir teste", printTestReceipt)
	addAction("Abrir log", openLogFile)
	_ = appTray.ContextMenu().Actions().Add(walk.NewSeparatorAction())
	addAction("Sair", func() {
		_ = appTray.SetVisible(false)
		appWorker.Stop()
		walk.App().Exit(0)
	})

	appTray.MouseDown().Attach(func(_, _ int, btn walk.MouseButton) {
		if btn == walk.LeftButton {
			openSettingsDialog()
		}
	})
	_ = cfg // usado na inicialização acima
}

func openSettingsDialog() {
	current, _ := loadConfig()
	ok, newCfg := runSettingsDialog(appWindow, current)
	if !ok {
		return
	}
	if err := saveConfig(newCfg); err != nil {
		walk.MsgBox(appWindow, "BoraPede", "Erro ao salvar configuração:\n"+err.Error(), walk.MsgBoxIconWarning)
		return
	}
	setStartWithWindows(newCfg.StartWithWindows)
	appWorker.UpdateConfig(newCfg)
	log.Printf("Configuração salva. Impressora: %q", newCfg.Printer)
}

func printTestReceipt() {
	cfg, _ := loadConfig()
	receipt := "BoraPede\r\nCUPOM NAO FISCAL\r\nTeste de impressao\r\n" +
		time.Now().Format("02/01/2006 15:04") + "\r\n\r\n"

	job := PrintJob{CodigoPedido: "TESTE", PaperWidth: 80, Copies: 1, ReceiptText: receipt}
	if err := printJob(cfg, job); err != nil {
		walk.MsgBox(appWindow, "Falha no teste", err.Error(), walk.MsgBoxIconWarning)
	} else {
		walk.MsgBox(appWindow, "BoraPede", "Teste enviado para a impressora.", walk.MsgBoxIconInformation)
	}
}

func openLogFile() {
	path := logFilePath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		_ = os.WriteFile(path, nil, 0644)
	}
	_ = exec.Command("notepad.exe", path).Start()
}

// loadTrayIcon tenta carregar o ícone do mesmo diretório do executável.
func loadTrayIcon() *walk.Icon {
	exePath, err := os.Executable()
	if err != nil {
		return nil
	}
	icoPath := filepath.Join(filepath.Dir(exePath), "borapede.ico")
	icon, err := walk.NewIconFromFile(icoPath)
	if err != nil {
		return nil
	}
	return icon
}
