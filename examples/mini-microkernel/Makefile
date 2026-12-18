CROSS_COMPILE ?= aarch64-linux-gnu-
CC      := $(CROSS_COMPILE)gcc
OBJCOPY := $(CROSS_COMPILE)objcopy

CFLAGS  := -ffreestanding -nostdlib -nostartfiles -fno-pie -fno-stack-protector \
           -mgeneral-regs-only -O2 -Wall -Wextra
LDFLAGS := -nostdlib -nostartfiles -no-pie -Wl,-T,linker.ld -Wl,--build-id=none

TARGET_ELF := mini_microkernel.elf
TARGET_BIN := mini_microkernel.bin

.PHONY: all clean

all: $(TARGET_ELF) $(TARGET_BIN)

$(TARGET_ELF): boot.S kmain.c linker.ld
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ boot.S kmain.c

$(TARGET_BIN): $(TARGET_ELF)
	$(OBJCOPY) -O binary $< $@

clean:
	rm -f $(TARGET_ELF) $(TARGET_BIN) *.o
