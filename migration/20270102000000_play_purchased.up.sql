-- a purchased song was refused, because the procedure went on to the exception.
CREATE OR REPLACE PROCEDURE play(id_in integer, username_in varchar(255)) AS
$$
  BEGIN
    IF free(id_in) THEN
      CALL increase_view(id_in);
      RETURN;
    END IF;
    IF premium_user_validation(username_in) THEN
      CALL increase_view(id_in);
      RETURN;
    END IF;
    IF isPaid(username_in, id_in) THEN
      CALL increase_view(id_in);
      RETURN;
    END IF;
    RAISE EXCEPTION 'user % cannot play %', username_in, id_in;
  END;
$$
LANGUAGE plpgsql;
