#include <termios.h>
#include "header.h"
#include <openssl/evp.h>
#include <openssl/rand.h>
#include <openssl/crypto.h>

#define SALT_SIZE 16
#define HASH_SIZE 32
#define ITERATIONS 600000

int hexToBytes(const char *hex, unsigned char *bytes, int length)
{
    for (int i = 0; i < length; i++)
    {
        if (sscanf(hex + i * 2, "%2hhx", &bytes[i]) != 1)
        {
            return 0;
        }
    }

    return 1;
}

int verifyPassword(const char *password, const char *stored)
{
    unsigned char salt[SALT_SIZE];
    unsigned char hash[HASH_SIZE];
    unsigned char calculated[HASH_SIZE];

    if (strlen(stored) != 97 || stored[32] != '$')
    {
        return 0;
    }

    if (!hexToBytes(stored, salt, SALT_SIZE))
    {
        return 0;
    }

    if (!hexToBytes(stored + 33, hash, HASH_SIZE))
    {
        return 0;
    }

    if (PKCS5_PBKDF2_HMAC(password, strlen(password),
                          salt, SALT_SIZE,
                          ITERATIONS, EVP_sha256(),
                          HASH_SIZE, calculated) != 1)
    {
        return 0;
    }

    return CRYPTO_memcmp(hash, calculated, HASH_SIZE) == 0;
}
int hashPassword(const char *password, char *output)
{
    unsigned char salt[SALT_SIZE];
    unsigned char hash[HASH_SIZE];

    if (RAND_bytes(salt, SALT_SIZE) != 1)
    {
        return 0;
    }

    if (PKCS5_PBKDF2_HMAC(password, strlen(password),
                          salt, SALT_SIZE,
                          ITERATIONS, EVP_sha256(),
                          HASH_SIZE, hash) != 1)
    {
        return 0;
    }
    const char hex[] = "0123456789abcdef";

    for (int i = 0; i < SALT_SIZE; i++)
    {
        output[i * 2] = hex[salt[i] >> 4];
        output[i * 2 + 1] = hex[salt[i] & 0x0F];
    }

    output[32] = '$';

    for (int i = 0; i < HASH_SIZE; i++)
    {
        output[33 + i * 2] = hex[hash[i] >> 4];
        output[34 + i * 2] = hex[hash[i] & 0x0F];
    }

    output[97] = '\0';

    return 1;
}

void loginMenu(char a[50], char pass[50])
{
    struct termios oflags, nflags;

    system("clear");
    printf("\n\n\t\t\033[1;36m========= ATM LOGIN =========\033[0m\n");
    printf("\n\t\t\033[1;34m+------------------------------+\033[0m\n");
    printf("\t\t\033[1;36m|          USER LOGIN          |\033[0m\n");
    printf("\t\t\033[1;34m+------------------------------+\033[0m\n");
    printf("\n\t\t\033[1;33mUsername: \033[0m");
    scanf("%s", a);

    // disabling echo
    tcgetattr(fileno(stdin), &oflags);
    nflags = oflags;
    nflags.c_lflag &= ~ECHO;
    nflags.c_lflag |= ECHONL;

    if (tcsetattr(fileno(stdin), TCSANOW, &nflags) != 0)
    {
        perror("tcsetattr");
        return exit(1);
    }
    printf("\n\t\t\033[1;33mPassword: \033[0m");
    scanf("%49s", pass);

    // restore terminal
    if (tcsetattr(fileno(stdin), TCSANOW, &oflags) != 0)
    {
        perror("tcsetattr");
        return exit(1);
    }
};

const char *getPassword(struct User *u, sqlite3 *db)
{
    sqlite3_stmt *stmt;
    static char password[100];

    const char *sql = "SELECT id, password FROM users WHERE username = ?;";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return "no user found";
    }

    sqlite3_bind_text(stmt, 1, u->name, -1, SQLITE_TRANSIENT);

    rc = sqlite3_step(stmt);

    if (rc == SQLITE_ROW)
    {
        u->id = sqlite3_column_int(stmt, 0);

        strcpy(password, (const char *)sqlite3_column_text(stmt, 1));

        sqlite3_finalize(stmt);
        return password;
    }

    sqlite3_finalize(stmt);
    return "no user found";
}
int registerMenu(struct User *u, sqlite3 *db)
{
    char hashedPassword[100];

    system("clear");

    printf("\n\n\t\t\033[1;36m========= ATM REGISTER =========\033[0m\n");
    printf("\n\t\t\033[1;34m+------------------------------+\033[0m\n");
    printf("\t\t\033[1;36m|       USER REGISTRATION      |\033[0m\n");
    printf("\t\t\033[1;34m+------------------------------+\033[0m\n");

    printf("\n\t\t\033[1;33mUsername: \033[0m");
    scanf("%49s", u->name);
    int exists = usernameExists(db, u->name);

    if (exists == 1)
    {
        printf("\n\t\t\033[1;31mUsername already exists!\033[0m\n");
        return 0;
    }

    if (exists == -1)
    {
        printf("\n\t\t\033[1;31mDatabase error checking username!\033[0m\n");
        return 0;
    }

    printf("\n\t\t\033[1;33mPassword: \033[0m");
    scanf("%49s", u->password);
    if (!hashPassword(u->password, hashedPassword))
    {
       printf("\n\t\t\033[1;31mPassword hashing failed!\033[0m\n");
        return 0;
    }

    strcpy(u->password, hashedPassword);

    if (!insertUser(db, *u))
    {
        return 0;
    }

    return 1;
}

int findUserId(char username[50], sqlite3 *db)
{
    sqlite3_stmt *stmt;

    const char *sql = "SELECT id FROM users WHERE username = ?;";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("\033[1;31mSQL error: %s\033[0m\n", sqlite3_errmsg(db));
        return -1;
    }

    sqlite3_bind_text(stmt, 1, username, -1, SQLITE_TRANSIENT);

    rc = sqlite3_step(stmt);

    if (rc == SQLITE_ROW)
    {
        int userId = sqlite3_column_int(stmt, 0);

        sqlite3_finalize(stmt);
        return userId;
    }

    sqlite3_finalize(stmt);
    return -1;
}