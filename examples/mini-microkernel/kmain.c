/* Minimal ARM64 microkernel/bare-metal OS smoke kernel for sys-matrix-ci */
#include <stdint.h>

#define PL011_UART0_BASE 0x09000000UL
#define UART_DR          (*(volatile uint32_t *)(PL011_UART0_BASE + 0x00UL))
#define UART_FR          (*(volatile uint32_t *)(PL011_UART0_BASE + 0x18UL))
#define UART_FR_BUSY     (1U << 3)
#define UART_FR_TXFF     (1U << 5)

#define PSCI_0_2_FN_SYSTEM_OFF 0x84000008UL

static void uart_putc(char c) {
    while (UART_FR & UART_FR_TXFF) {
        /* wait for FIFO space */
    }
    UART_DR = (uint32_t)(unsigned char)c;
}

static void uart_puts(const char *s) {
    while (*s) {
        uart_putc(*s++);
    }
}

static void uart_flush(void) {
    while (UART_FR & UART_FR_BUSY) {
        /* wait for TX shift register drain */
    }
}

static void psci_system_off(void) {
    register uint64_t x0 __asm__("x0") = PSCI_0_2_FN_SYSTEM_OFF;
    __asm__ volatile("hvc #0" : "+r"(x0) : : "memory");
}

void kmain(void) {
    uart_puts("[mini-microkernel] ARM64 freestanding boot OK (sys-matrix-ci)\r\n");
    uart_puts("[mini-microkernel] PL011 UART0 online -> requesting PSCI SYSTEM_OFF\r\n");
    uart_flush();
    psci_system_off();
}
