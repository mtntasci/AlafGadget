<?php
$q1 = "SELECT * FROM users WHERE id = $userId";
$q2 = "DELETE FROM sessions WHERE token = '" . $token . "'";
