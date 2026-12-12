#include "header.h"
#include <sys/wait.h>

void success(struct User u, sqlite3 *db)
{
    int option;
    printf("\n\t\t\033[1;32m✔ SUCCESS!\033[0m\n\n");
invalid:
    printf("\n\t\t\033[1;33m[1] Main Menu     [0] Exit\033[0m\n");
    printf("\t\t\033[1;33mSelect an option: \033[0m");
    scanf("%d", &option);
    system("clear");
    if (option == 1)
    {
        mainMenu(u, db);
    }
    else if (option == 0)
    {
        exit(1);
    }
    else
    {
        printf("\n\t\t\033[1;31mInvalid option! Please try again.\033[0m\n");
        goto invalid;
    }
}

void createNewAcc(struct User u, sqlite3 *db)
{
    struct Record r;

noAccount:
    system("clear");
    printf("\n\t\t\033[1;36m======= CREATE NEW ACCOUNT =======\033[0m\n");

    printf("\n\t\t\033[1;33mEnter today's date (mm/dd/yyyy): \033[0m");
    scanf("%d/%d/%d", &r.deposit.month, &r.deposit.day, &r.deposit.year);
    printf("\n\t\t\033[1;33mEnter the account number: \033[0m");

    scanf("%d", &r.accountNbr);
    int exists = accountExists(db, u.id, r.accountNbr);

    if (exists == 1)
    {
        printf("\n\t\t\033[1;31mThis account already exists for this user!\033[0m\n");
        goto noAccount;
    }

    if (exists == -1)
    {
        printf("\n\t\t\033[1;31mDatabase error checking account!\033[0m\n");
        return;
    }

    printf("\n\t\t\033[1;33mEnter the country: \033[0m");
    scanf("%s", r.country);
    printf("\n\t\t\033[1;33mEnter the phone number: \033[0m");
    scanf("%19s", r.phone);
    printf("\n\t\t\033[1;33mEnter amount to deposit: $\033[0m");
    scanf("%lf", &r.amount);
    printf("\n\t\t\033[1;33mChoose the type of account:\033[0m\n");
    printf("\t\t-> Saving\n");
    printf("\t\t-> Current\n");
    printf("\t\t-> Fixed01 (1 year)\n");
    printf("\t\t-> Fixed02 (2 years)\n");
    printf("\t\t-> Fixed03 (3 years)\n");
    printf("\n\t\t\033[1;33mEnter your choice: \033[0m");
    scanf("%s", r.accountType);

    r.userId = u.id;
    strcpy(r.name, u.name);
    r.withdraw.month = 0;
    r.withdraw.day = 0;
    r.withdraw.year = 0;

    if (!insertAccount(db, r))
    {
        printf("\n\t\t\033[1;31mError saving account!\033[0m\n");
        return;
    }

    success(u, db);
}

void checkAllAccounts(struct User u, sqlite3 *db)
{

    system("clear");
    printf("\n\t\t\033[1;36m======= ACCOUNTS FOR %s =======\033[0m\n\n", u.name);
    displayAccounts(db, u);

    success(u, db);
}
void updateAccountInfo(struct User u, sqlite3 *db)
{

    int accountNbr;
    sqlite3_stmt *stmt;
    int rc;

    printf("\nEnter the account number you want to update: ");
    scanf("%d", &accountNbr);

    const char *sql = "UPDATE accounts SET country = ?, phone = ? "
                      "WHERE user_id = ? AND account_nbr = ?;";

    rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }

    char country[100];
    char phone[20];

    printf("\nEnter the new country: ");
    scanf("%99s", country);

    printf("\nEnter the new phone number: ");
    scanf("%19s", phone);

    sqlite3_bind_text(stmt, 1, country, -1, SQLITE_TRANSIENT);
    sqlite3_bind_text(stmt, 2, phone, -1, SQLITE_TRANSIENT);
    sqlite3_bind_int(stmt, 3, u.id);
    sqlite3_bind_int(stmt, 4, accountNbr);

    rc = sqlite3_step(stmt);

    if (rc != SQLITE_DONE)
    {
        printf("\nError updating account: %s\n", sqlite3_errmsg(db));
        sqlite3_finalize(stmt);
        return;
    }

    sqlite3_finalize(stmt);

    if (sqlite3_changes(db) > 0)
    {
        printf("\nAccount updated successfully!\n");
    }
    else
    {
        printf("\nAccount not found!\n");
    }
}
void checkAccountDetails(struct User u, sqlite3 *db)
{
    sqlite3_stmt *stmt;

    const char *sql = "SELECT account_nbr, name, country, phone, amount, "
                      "account_type, deposit_month, deposit_day, deposit_year "
                      "FROM accounts WHERE user_id = ? AND account_nbr = ?;";

    int rc;
    int accountNbr;
    int found = 0;
    double interest;

    printf("\nEnter the account number: ");
    scanf("%d", &accountNbr);

    rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }
    sqlite3_bind_int(stmt, 1, u.id);
    sqlite3_bind_int(stmt, 2, accountNbr);

    if ((rc = sqlite3_step(stmt)) == SQLITE_ROW)
    {
        found = 1;
        printf("\nAccount Number: %d", sqlite3_column_int(stmt, 0));
        printf("\nAccount Holder: %s", (const char *)sqlite3_column_text(stmt, 1));
        printf("\nCountry: %s", (const char *)sqlite3_column_text(stmt, 2));
        printf("\nPhone: %s", (const char *)sqlite3_column_text(stmt, 3));
        printf("\nAmount: %.2f", sqlite3_column_double(stmt, 4));
        printf("\nAccount Type: %s", (const char *)sqlite3_column_text(stmt, 5));
        printf("\nDeposit Date: %d/%d/%d",
               sqlite3_column_int(stmt, 6),
               sqlite3_column_int(stmt, 7),
               sqlite3_column_int(stmt, 8));

        if (strcmp((const char *)sqlite3_column_text(stmt, 5), "saving") == 0)
        {
            interest = sqlite3_column_double(stmt, 4) * 0.07;
            printf("\nInterest: %.2f\n", interest);
        }
        else if (strcmp((const char *)sqlite3_column_text(stmt, 5), "fixed01") == 0)
        {
            interest = sqlite3_column_double(stmt, 4) * 0.04;
            printf("\nInterest: %.2f\n", interest);
        }
        else if (strcmp((const char *)sqlite3_column_text(stmt, 5), "fixed02") == 0)
        {
            interest = sqlite3_column_double(stmt, 4) * 0.05;
            printf("\nInterest: %.2f\n", interest);
        }
        else if (strcmp((const char *)sqlite3_column_text(stmt, 5), "fixed03") == 0)
        {
            interest = sqlite3_column_double(stmt, 4) * 0.08;
            printf("\nInterest: %.2f\n", interest);
        }
        else if (strcmp((const char *)sqlite3_column_text(stmt, 5), "current") == 0)
        {
            interest = 0;
            printf("\nInterest: %.2f\n", interest);
        }
    }

    sqlite3_finalize(stmt);

    if (found == 0)
    {
        printf("\nAccount not found!\n");
    }
}
void makeTransaction(struct User u, sqlite3 *db)
{
    int accountNbr;
    int option;
    double amount;
    sqlite3_stmt *stmt;
    int rc;
    double balance;
    char accountType[20];

    printf("\nEnter the account number: ");
    scanf("%d", &accountNbr);

    const char *sql = "SELECT amount, account_type FROM accounts "
                      "WHERE user_id = ? AND account_nbr = ?;";

    rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }

    sqlite3_bind_int(stmt, 1, u.id);
    sqlite3_bind_int(stmt, 2, accountNbr);

    rc = sqlite3_step(stmt);

    if (rc != SQLITE_ROW)
    {
        printf("\nAccount not found!\n");
        sqlite3_finalize(stmt);
        return;
    }

    balance = sqlite3_column_double(stmt, 0);

    snprintf(accountType, sizeof(accountType), "%s",
             (const char *)sqlite3_column_text(stmt, 1));

    sqlite3_finalize(stmt);

    if (strcmp(accountType, "fixed01") == 0 ||
        strcmp(accountType, "fixed02") == 0 ||
        strcmp(accountType, "fixed03") == 0)
    {
        printf("\nTransactions are not allowed on fixed accounts!\n");
        return;
    }
    printf("\n1. Deposit");
    printf("\n2. Withdraw");
    printf("\nChoose an option: ");
    scanf("%d", &option);

    printf("\nEnter the amount: ");
    scanf("%lf", &amount);
    if (amount <= 0)
    {
        printf("\nInvalid amount!\n");
        return;
    }
    else if (option == 1)
    {
        balance += amount;
    }
    else if (option == 2)
    {
        if (amount > balance)
        {
            printf("\nInsufficient balance!\n");
            return;
        }

        balance -= amount;
    }
    else
    {
        printf("\nInvalid transaction option!\n");
        return;
    }
    const char *updateSql = "UPDATE accounts SET amount = ? "
                            "WHERE user_id = ? AND account_nbr = ?;";

    rc = sqlite3_prepare_v2(db, updateSql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }
    sqlite3_bind_double(stmt, 1, balance);
    sqlite3_bind_int(stmt, 2, u.id);
    sqlite3_bind_int(stmt, 3, accountNbr);

    rc = sqlite3_step(stmt);

    if (rc == SQLITE_DONE)
    {
        printf("\nAccount balance updated successfully!\n");
    }
    else
    {
        printf("\nError updating account balance: %s\n", sqlite3_errmsg(db));
    }

    sqlite3_finalize(stmt);
}
void removeAccount(struct User u, sqlite3 *db)
{
    int accountNbr;
    sqlite3_stmt *stmt;
    int rc;

    printf("\nEnter the account number you want to remove: ");
    scanf("%d", &accountNbr);

    const char *sql = "DELETE FROM accounts "
                      "WHERE user_id = ? AND account_nbr = ?;";

    rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }
    sqlite3_bind_int(stmt, 1, u.id);
    sqlite3_bind_int(stmt, 2, accountNbr);

    rc = sqlite3_step(stmt);

    if (rc != SQLITE_DONE)
    {
        printf("\nError removing account: %s\n", sqlite3_errmsg(db));
        sqlite3_finalize(stmt);
        return;
    }

    sqlite3_finalize(stmt);
    if (sqlite3_changes(db) > 0)
    {
        printf("\nAccount removed successfully!\n");
    }
    else
    {
        printf("\nAccount not found!\n");
    }
}
void transferOwnership(struct User u, sqlite3 *db)
{
    int fd[2];
    pid_t pid;
    char message[100];
    char newOwner[50];
    int accountNbr;
    int newUserId;
    sqlite3_stmt *stmt;
    int rc;

    printf("\nEnter the account number you want to transfer: ");
    if (scanf("%d", &accountNbr) != 1)
    {
        printf("\nInvalid account number!\n");
        return;
    }
    printf("\nEnter the username of the new owner: ");

    scanf("%49s", newOwner);

    newUserId = findUserId(newOwner, db);

    if (newUserId == -1)
    {
        printf("\nUser not found!\n");
        return;
    }
    if (newUserId == u.id)
    {
        printf("\nThis account already belongs to you!\n");
        return;
    }
    const char *sql = "UPDATE accounts SET user_id = ?, name = ? "
                      "WHERE user_id = ? AND account_nbr = ?;";

    rc = sqlite3_prepare_v2(db, sql, -1, &stmt, NULL);

    if (rc != SQLITE_OK)
    {
        printf("SQL error: %s\n", sqlite3_errmsg(db));
        return;
    }
    sqlite3_bind_int(stmt, 1, newUserId);
    sqlite3_bind_text(stmt, 2, newOwner, -1, SQLITE_TRANSIENT);
    sqlite3_bind_int(stmt, 3, u.id);
    sqlite3_bind_int(stmt, 4, accountNbr);

    rc = sqlite3_step(stmt);

    if (rc != SQLITE_DONE)
    {
        printf("\nError transferring ownership: %s\n", sqlite3_errmsg(db));
        sqlite3_finalize(stmt);
        return;
    }

    sqlite3_finalize(stmt);

    if (sqlite3_changes(db) > 0)
    {
        printf("\nOwnership transferred successfully!\n");

        if (pipe(fd) == -1)
        {
            printf("\nPipe creation failed!\n");
            return;
        }
        pid = fork();

        if (pid == -1)
        {
            printf("\nProcess creation failed!\n");
            close(fd[0]);
            close(fd[1]);
            return;
        }
        if (pid == 0)
        {
            close(fd[1]);

            ssize_t bytesRead = read(fd[0], message, sizeof(message) - 1);

            if (bytesRead > 0)
            {
                message[bytesRead] = '\0';
                printf("\nNotification: %s\n", message);
            }

            close(fd[0]);
            _exit(0);
        }
        else
        {
            close(fd[0]);

            snprintf(message, sizeof(message),
                     "Account %d transferred to %s",
                     accountNbr, newOwner);

            write(fd[1], message, strlen(message) + 1);

            close(fd[1]);
            wait(NULL);
        }
    }
    else
    {
        printf("\nAccount not found!\n");
    }


}