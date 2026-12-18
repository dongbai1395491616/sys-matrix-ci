obj-m += hello_kmod.o

KDIR ?= $(if $(KSRC),$(KSRC),/lib/modules/$(shell uname -r)/build)
PWD  := $(shell pwd)

.PHONY: all modules clean

all: modules

modules:
	$(MAKE) -C $(KDIR) M=$(PWD) modules

clean:
	$(MAKE) -C $(KDIR) M=$(PWD) clean
