package config

import (
	"os"

	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
)

func PrepareTLS(rail miso.Rail) error {
	dir, err := ensureTicketboxDir()
	if err != nil {
		return err
	}
	hostname, err := os.Hostname()
	if err != nil {
		return errs.Wrap(err)
	}
	cert, err := remote.EnsureCertificate(dir, remote.LanIPv4Addresses(rail), hostname)
	if err != nil {
		return err
	}
	miso.SetProp(miso.PropServerHttpsEnabled, true)
	miso.SetProp(miso.PropServerHttpsCertFile, cert.CertPath)
	miso.SetProp(miso.PropServerHttpsKeyFile, cert.KeyPath)
	return nil
}
