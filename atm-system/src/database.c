#include <stdio.h>
#include <sqlite3.h>
#include "header.h"

int openDatabase(sqlite3 **db)
{
    int rc = sqlite3_open("data/atm.db", db);

    if (rc != SQLITE_OK)
    {
        printf("Cannot open database: %s\n", sqlite3_errmsg(*db));
        return 0;
    }

    printf("Database opened successfully!\n");
    return 1;
}
int createUsersTable(sqlite3 *db)
{
    const char *sql = "CREATE TABLE IF NOT EXISTS users ("
                      "id INTEGER PRIMARY KEY,"
                      "username TEXT NOT NULL UNIQUE,"
                      "password TEXT NOT NULL);";

    char *errMsg = NULL;

    int rc = sqlite3_exec(db, sql, NULL, NULL, &errMsg);
    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", errMsg);
        sqlite3_free(errMsg);
        return 0;
    }

    printf("Users table created successfully!\n");
    return 1;
}
int insertUser(sqlite3 *db, struct User u)
{
    sqlite3_stmt *stmt;
    const char *sql = "INSERT INTO users (username, password) "
                      "VALUES (?, ?);";
    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK) // rc is recturn code
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return 0;
    }

    sqlite3_bind_text(stmt, 1, u.name, -1, SQLITE_TRANSIENT);
    sqlite3_bind_text(stmt, 2, u.password, -1, SQLITE_TRANSIENT);
    rc = sqlite3_step(stmt);

    if (rc != SQLITE_DONE)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        sqlite3_finalize(stmt);
        return 0;
    }
    sqlite3_finalize(stmt);

    printf("User inserted successfully!\n");
    return 1;
}

int insertAccount(sqlite3 *db, struct Record r)
{
    sqlite3_stmt *stmt;

    const char *sql = "INSERT INTO accounts ("
                      "user_id, name, account_nbr, "
                      "deposit_month, deposit_day, deposit_year, "
                      "country, phone, amount, account_type, "
                      "withdraw_month, withdraw_day, withdraw_year"
                      ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return 0;
    }
    sqlite3_bind_int(stmt, 1, r.userId);
    sqlite3_bind_text(stmt, 2, r.name, -1, SQLITE_TRANSIENT);
    sqlite3_bind_int(stmt, 3, r.accountNbr);
    sqlite3_bind_int(stmt, 4, r.deposit.month);
    sqlite3_bind_int(stmt, 5, r.deposit.day);
    sqlite3_bind_int(stmt, 6, r.deposit.year);
    sqlite3_bind_text(stmt, 7, r.country, -1, SQLITE_TRANSIENT);
    sqlite3_bind_text(stmt, 8, r.phone, -1, SQLITE_TRANSIENT);
    sqlite3_bind_double(stmt, 9, r.amount);
    sqlite3_bind_text(stmt, 10, r.accountType, -1, SQLITE_TRANSIENT);
    sqlite3_bind_int(stmt, 11, r.withdraw.month);
    sqlite3_bind_int(stmt, 12, r.withdraw.day);
    sqlite3_bind_int(stmt, 13, r.withdraw.year);

    rc = sqlite3_step(stmt);

    sqlite3_finalize(stmt);

    return rc == SQLITE_DONE;
}

int accountExists(sqlite3 *db, int userId, int accountNbr)
{

    sqlite3_stmt *stmt;

    const char *sql = "SELECT 1 FROM accounts "
                      "WHERE user_id = ? AND account_nbr = ?;";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return -1;
    }

    sqlite3_bind_int(stmt, 1, userId);
    sqlite3_bind_int(stmt, 2, accountNbr);

    rc = sqlite3_step(stmt);

    sqlite3_finalize(stmt);

    if (rc == SQLITE_ROW)
        return 1;

    if (rc == SQLITE_DONE)
        return 0;

    return -1;
}

int usernameExists(sqlite3 *db, char username[50])
{
    sqlite3_stmt *stmt;

    const char *sql = "SELECT 1 FROM users WHERE username = ?;";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return -1;
    }

    sqlite3_bind_text(stmt, 1, username, -1, SQLITE_TRANSIENT);

    rc = sqlite3_step(stmt);

    sqlite3_finalize(stmt);

    if (rc == SQLITE_ROW)
        return 1;

    if (rc == SQLITE_DONE)
        return 0;

    return -1;
}

void displayAccounts(sqlite3 *db, struct User u)
{
    sqlite3_stmt *stmt;

    const char *sql = "SELECT account_nbr, deposit_day, deposit_month, "
                      "deposit_year, country, phone, amount, account_type "
                      "FROM accounts WHERE user_id = ?;";

    int rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }

    sqlite3_bind_int(stmt, 1, u.id);

    int found = 0;

    while ((rc = sqlite3_step(stmt)) == SQLITE_ROW)
    {
        found = 1;

        printf("_____________________\n");
        printf("\nAccount number:%d\nDeposit Date:%d/%d/%d\nCountry:%s\nPhone number:%s\nAmount deposited: $%.2f\nType Of Account:%s\n",
               sqlite3_column_int(stmt, 0),
               sqlite3_column_int(stmt, 1),
               sqlite3_column_int(stmt, 2),
               sqlite3_column_int(stmt, 3),
               sqlite3_column_text(stmt, 4),
               sqlite3_column_text(stmt, 5),
               sqlite3_column_double(stmt, 6),
               sqlite3_column_text(stmt, 7));
    }

    if (!found)
        printf("No accounts found.\n");

    sqlite3_finalize(stmt);
}

int createAccountsTable(sqlite3 *db)
{
    const char *sql = "CREATE TABLE IF NOT EXISTS accounts ("
                      "id INTEGER PRIMARY KEY,"
                      "user_id INTEGER NOT NULL,"
                      "name TEXT NOT NULL,"
                      "account_nbr INTEGER NOT NULL,"
                      "deposit_month INTEGER,"
                      "deposit_day INTEGER,"
                      "deposit_year INTEGER,"
                      "country TEXT,"
                      "phone TEXT,"
                      "amount REAL,"
                      "account_type TEXT,"
                      "withdraw_month INTEGER,"
                      "withdraw_day INTEGER,"
                      "withdraw_year INTEGER);";

    char *errMsg = NULL;

    int rc = sqlite3_exec(db, sql, NULL, NULL, &errMsg);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", errMsg);
        sqlite3_free(errMsg);
        return 0;
    }

    printf("Accounts table created successfully!\n");
    return 1;
}
